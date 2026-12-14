package ratelimit

import (
	"context"
	"fmt"
	"time"
)

// IncrWindowScript is the Lua script a Redis-backed Counter must run so the
// increment and its TTL are applied in one atomic round trip: INCR, then
// PEXPIRE when the key is new or has no TTL (for example after an earlier
// failure). KEYS[1] is the key, ARGV[1] the window in milliseconds; it returns
// the new counter value.
const IncrWindowScript = `local n = redis.call('INCR', KEYS[1])
if n == 1 or redis.call('PTTL', KEYS[1]) < 0 then
  redis.call('PEXPIRE', KEYS[1], ARGV[1])
end
return n`

// Counter is the shared store of a fixed-window limit.
type Counter interface {
	// IncrWindow atomically increments key by 1 and guarantees it has a TTL of
	// window (set when the key is new or has none), returning the new value.
	IncrWindow(ctx context.Context, key string, window time.Duration) (int64, error)
}

// ScriptEvaluator runs a Lua script on Redis (for example go-redis Eval).
type ScriptEvaluator interface {
	Eval(ctx context.Context, script string, keys []string, args ...interface{}) (interface{}, error)
}

type scriptCounter struct{ eval ScriptEvaluator }

// NewScriptCounter returns a Counter that runs IncrWindowScript through eval.
func NewScriptCounter(eval ScriptEvaluator) (Counter, error) {
	if eval == nil {
		return nil, fmt.Errorf("%w: script evaluator is required", ErrInvalidLimit)
	}
	return &scriptCounter{eval: eval}, nil
}

func (c *scriptCounter) IncrWindow(ctx context.Context, key string, window time.Duration) (int64, error) {
	ms := window.Milliseconds()
	if ms < 1 {
		ms = 1
	}
	res, err := c.eval.Eval(ctx, IncrWindowScript, []string{key}, ms)
	if err != nil {
		return 0, err
	}
	switch v := res.(type) {
	case int64:
		return v, nil
	case int:
		return int64(v), nil
	default:
		return 0, fmt.Errorf("ratelimit: unexpected script result %T", res)
	}
}

// WindowConfig configures NewWindow.
type WindowConfig struct {
	// Limit is the number of requests one key may make per Window.
	Limit int64
	// Window is the fixed window length.
	Window time.Duration
	// Prefix namespaces the counter keys; empty means "rl:".
	Prefix string
}

// Window is a fixed-window limit shared through a Counter: each key may make
// Limit requests per Window.
type Window struct {
	counter Counter
	cfg     WindowConfig
}

// NewWindow builds a fixed-window limiter over counter.
func NewWindow(counter Counter, cfg WindowConfig) (*Window, error) {
	if counter == nil {
		return nil, fmt.Errorf("%w: counter is required", ErrInvalidLimit)
	}
	if cfg.Limit <= 0 {
		return nil, fmt.Errorf("%w: limit must be positive, got %d", ErrInvalidLimit, cfg.Limit)
	}
	if cfg.Window <= 0 {
		return nil, fmt.Errorf("%w: window must be positive", ErrInvalidLimit)
	}
	if cfg.Prefix == "" {
		cfg.Prefix = "rl:"
	}
	return &Window{counter: counter, cfg: cfg}, nil
}

// Allow counts one request for key and reports whether it is within the limit.
// A counter error is returned as is: the caller decides to fail open or closed.
func (w *Window) Allow(ctx context.Context, key string) (bool, error) {
	if key == "" {
		key = "_"
	}
	n, err := w.counter.IncrWindow(ctx, w.cfg.Prefix+key, w.cfg.Window)
	if err != nil {
		return false, err
	}
	return n <= w.cfg.Limit, nil
}
