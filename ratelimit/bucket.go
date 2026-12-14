package ratelimit

import (
	"sync"
	"time"
)

// Bucket is a process-local token bucket: it starts full, gains one token every
// interval and never holds more than capacity tokens. It is safe for
// concurrent use.
type Bucket struct {
	mu       sync.Mutex
	capacity int64
	interval time.Duration
	tokens   int64
	last     time.Time // the instant up to which refills are accounted for
}

// NewBucket returns a full bucket. A non-positive interval means one token per
// nanosecond.
func NewBucket(capacity int64, interval time.Duration) *Bucket {
	if interval <= 0 {
		interval = time.Nanosecond
	}
	return &Bucket{capacity: capacity, interval: interval, tokens: capacity, last: time.Now()}
}

// refill adds the tokens earned since last. Callers hold b.mu.
func (b *Bucket) refill(now time.Time) {
	earned := int64(now.Sub(b.last) / b.interval)
	if earned <= 0 {
		return
	}
	if b.tokens += earned; b.tokens >= b.capacity {
		b.tokens = b.capacity
		b.last = now
		return
	}
	b.last = b.last.Add(time.Duration(earned) * b.interval)
}

// Take removes up to n tokens and returns how many it removed.
func (b *Bucket) Take(n int64) int64 {
	b.mu.Lock()
	defer b.mu.Unlock()
	b.refill(time.Now())
	if n > b.tokens {
		n = b.tokens
	}
	if n < 0 {
		n = 0
	}
	b.tokens -= n
	return n
}

// Allow takes one token and reports whether there was one.
func (b *Bucket) Allow() bool { return b.Take(1) == 1 }

// Available reports the tokens that could be taken now.
func (b *Bucket) Available() int64 {
	b.mu.Lock()
	defer b.mu.Unlock()
	b.refill(time.Now())
	return b.tokens
}
