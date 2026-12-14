package ratelimit

import (
	"errors"
	"fmt"
	"sync"
	"time"
)

// ErrInvalidLimit is returned (wrapped) for a non-positive rate, limit or window.
var ErrInvalidLimit = errors.New("ratelimit: invalid limit")

// DefaultMaxKeys bounds the memory of one Keyed limiter.
const DefaultMaxKeys = 100_000

// Keyed holds one token bucket per key, each allowing rate requests per second
// (burst = rate). It is process-local: use Window for a limit shared by
// several instances.
type Keyed struct {
	mu       sync.Mutex
	rate     int64
	interval time.Duration
	max      int
	buckets  map[string]*Bucket
	overflow *Bucket // shared by new keys while the set is full
	swept    time.Time
}

// NewKeyed returns a per-key limiter of rate requests per second. maxKeys <= 0
// means DefaultMaxKeys; past it, new keys share one overflow bucket.
func NewKeyed(rate int64, maxKeys int) (*Keyed, error) {
	if rate <= 0 {
		return nil, fmt.Errorf("%w: rate must be positive, got %d", ErrInvalidLimit, rate)
	}
	if maxKeys <= 0 {
		maxKeys = DefaultMaxKeys
	}
	interval := time.Duration(int64(time.Second) / rate)
	if interval <= 0 {
		interval = time.Nanosecond // rate above 1e9/s
	}
	return &Keyed{rate: rate, interval: interval, max: maxKeys,
		buckets: map[string]*Bucket{}, overflow: NewBucket(rate, interval)}, nil
}

// Allow takes one token from key's bucket and reports whether there was one.
func (k *Keyed) Allow(key string) bool { return k.bucket(key).Allow() }

// bucket returns key's bucket. A bucket that has refilled completely behaves
// like a new one, so idle buckets are dropped.
func (k *Keyed) bucket(key string) *Bucket {
	k.mu.Lock()
	defer k.mu.Unlock()
	if b, ok := k.buckets[key]; ok {
		return b
	}
	// Sweep once a minute, or when full (at most once per refill period).
	now := time.Now()
	full := len(k.buckets) >= k.max
	if now.Sub(k.swept) >= time.Minute || (full && now.Sub(k.swept) >= k.interval) {
		k.swept = now
		for key, b := range k.buckets {
			if b.Available() >= k.rate {
				delete(k.buckets, key)
			}
		}
		full = len(k.buckets) >= k.max
	}
	if full {
		return k.overflow
	}
	b := NewBucket(k.rate, k.interval)
	k.buckets[key] = b
	return b
}

// Len reports the number of tracked keys.
func (k *Keyed) Len() int {
	k.mu.Lock()
	defer k.mu.Unlock()
	return len(k.buckets)
}
