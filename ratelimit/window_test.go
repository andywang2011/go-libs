package ratelimit

import (
	"context"
	"strings"
	"sync"
	"testing"
	"time"
)

type fakeRedis struct {
	mu   sync.Mutex
	vals map[string]int64
	ttl  map[string]time.Duration
}

func newFakeRedis() *fakeRedis {
	return &fakeRedis{vals: map[string]int64{}, ttl: map[string]time.Duration{}}
}

func (f *fakeRedis) IncrWindow(_ context.Context, key string, window time.Duration) (int64, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.vals[key]++
	if _, ok := f.ttl[key]; !ok {
		f.ttl[key] = window
	}
	return f.vals[key], nil
}

// flakyRedis fails the first call before touching state, like a Redis blip.
type flakyRedis struct {
	*fakeRedis
	failed bool
}

func (f *flakyRedis) IncrWindow(ctx context.Context, key string, window time.Duration) (int64, error) {
	if !f.failed {
		f.failed = true
		return 0, context.DeadlineExceeded
	}
	return f.fakeRedis.IncrWindow(ctx, key, window)
}

// S-065: a failed call followed by a successful one leaves the key with a TTL.

// The script must increment and (re)apply the TTL in one round trip, including
// when the key exists without a TTL.
func TestIncrWindowScript_Contract(t *testing.T) {
	for _, want := range []string{"INCR", "PEXPIRE", "PTTL", "n == 1", "< 0"} {
		if !strings.Contains(IncrWindowScript, want) {
			t.Errorf("script missing %q:\n%s", want, IncrWindowScript)
		}
	}
}

type fakeEval struct {
	script string
	keys   []string
	args   []interface{}
	res    interface{}
	err    error
}

func (f *fakeEval) Eval(_ context.Context, script string, keys []string, args ...interface{}) (interface{}, error) {
	f.script, f.keys, f.args = script, keys, args
	return f.res, f.err
}

func TestScriptCounter_IncrWindow(t *testing.T) {
	ev := &fakeEval{res: int64(3)}
	c, err := NewScriptCounter(ev)
	if err != nil {
		t.Fatal(err)
	}
	n, err := c.IncrWindow(context.Background(), "rl:a", 1500*time.Millisecond)
	if err != nil || n != 3 {
		t.Fatalf("n=%d err=%v", n, err)
	}
	if ev.script != IncrWindowScript || len(ev.keys) != 1 || ev.keys[0] != "rl:a" {
		t.Fatalf("script/keys: %q %v", ev.script, ev.keys)
	}
	if len(ev.args) != 1 || ev.args[0] != int64(1500) {
		t.Fatalf("args = %v, want window in ms", ev.args)
	}
	// Sub-millisecond windows still get a TTL.
	if _, err := c.IncrWindow(context.Background(), "k", time.Microsecond); err != nil || ev.args[0] != int64(1) {
		t.Fatalf("args = %v err=%v", ev.args, err)
	}
}

func TestScriptCounter_ResultTypesAndErrors(t *testing.T) {
	ev := &fakeEval{res: 5}
	c, _ := NewScriptCounter(ev)
	if n, err := c.IncrWindow(context.Background(), "k", time.Second); err != nil || n != 5 {
		t.Fatalf("int result: n=%d err=%v", n, err)
	}
	ev.res = "oops"
	if _, err := c.IncrWindow(context.Background(), "k", time.Second); err == nil {
		t.Fatal("unexpected result type must error")
	}
	ev.err = context.Canceled
	if _, err := c.IncrWindow(context.Background(), "k", time.Second); err == nil {
		t.Fatal("eval error must propagate")
	}
	if _, err := NewScriptCounter(nil); err == nil {
		t.Fatal("nil evaluator must be rejected")
	}
}

func TestWindowAllow(t *testing.T) {
	r := newFakeRedis()
	w, err := NewWindow(r, WindowConfig{Limit: 2, Window: time.Minute, Prefix: "t:"})
	if err != nil {
		t.Fatal(err)
	}
	ctx := context.Background()
	for i, want := range []bool{true, true, false} {
		if ok, err := w.Allow(ctx, "a"); err != nil || ok != want {
			t.Fatalf("call %d: ok=%v err=%v", i+1, ok, err)
		}
	}
	if r.ttl["t:a"] != time.Minute {
		t.Fatalf("ttl=%v", r.ttl["t:a"])
	}
	if ok, _ := w.Allow(ctx, "b"); !ok {
		t.Fatal("key b shares a's counter")
	}
}

func TestNewWindowValidation(t *testing.T) {
	for _, tc := range []struct {
		c   Counter
		cfg WindowConfig
	}{
		{nil, WindowConfig{Limit: 1, Window: time.Second}},
		{newFakeRedis(), WindowConfig{Limit: 0, Window: time.Second}},
		{newFakeRedis(), WindowConfig{Limit: 1}},
	} {
		if _, err := NewWindow(tc.c, tc.cfg); err == nil {
			t.Fatalf("accepted %+v", tc.cfg)
		}
	}
}

// A failed call followed by a successful one leaves the key with a TTL, and
// the error reaches the caller.
func TestWindowFailureDoesNotLeaveKeyWithoutTTL(t *testing.T) {
	r := &flakyRedis{fakeRedis: newFakeRedis()}
	w, _ := NewWindow(r, WindowConfig{Limit: 100, Window: time.Minute, Prefix: "t:"})
	if _, err := w.Allow(context.Background(), "ip"); err == nil {
		t.Fatal("first Allow should surface the counter error")
	}
	if _, err := w.Allow(context.Background(), "ip"); err != nil {
		t.Fatalf("second Allow: %v", err)
	}
	if ttl, ok := r.ttl["t:ip"]; !ok || ttl != time.Minute {
		t.Fatalf("no TTL after recovery (ttl=%v set=%v)", ttl, ok)
	}
}
