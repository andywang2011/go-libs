package ratelimit

import (
	"sync"
	"testing"
	"time"
)

func TestBucketStartsFullAndDrains(t *testing.T) {
	b := NewBucket(3, time.Hour) // no refill during the test
	if got := b.Available(); got != 3 {
		t.Fatalf("available = %d, want 3", got)
	}
	if got := b.Take(2); got != 2 {
		t.Fatalf("take 2 = %d", got)
	}
	if got := b.Take(5); got != 1 {
		t.Fatalf("take 5 with 1 left = %d, want 1", got)
	}
	if got := b.Take(1); got != 0 {
		t.Fatalf("empty bucket gave %d tokens", got)
	}
}

func TestBucketRefillsAndCaps(t *testing.T) {
	b := NewBucket(2, 10*time.Millisecond)
	b.Take(2)
	time.Sleep(35 * time.Millisecond)
	if got := b.Available(); got != 2 {
		t.Fatalf("after 3 intervals available = %d, want the capacity 2", got)
	}
	time.Sleep(50 * time.Millisecond)
	if got := b.Available(); got != 2 {
		t.Fatalf("bucket exceeded its capacity: %d", got)
	}
}

func TestBucketNeverNegativeOrOversold(t *testing.T) {
	b := NewBucket(100, time.Hour)
	var wg sync.WaitGroup
	var mu sync.Mutex
	var granted int64
	for range 50 {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for range 10 {
				n := b.Take(1)
				mu.Lock()
				granted += n
				mu.Unlock()
			}
		}()
	}
	wg.Wait()
	if granted != 100 {
		t.Fatalf("granted %d tokens from a 100-token bucket", granted)
	}
	if b.Take(-4) != 0 {
		t.Fatal("negative take returned tokens")
	}
}

func TestBucketZeroIntervalDoesNotPanic(t *testing.T) {
	b := NewBucket(5, 0)
	if b.Take(1) != 1 {
		t.Fatal("zero-interval bucket refused a token")
	}
}

func TestBucketAllow(t *testing.T) {
	b := NewBucket(1, time.Hour)
	if !b.Allow() || b.Allow() {
		t.Fatal("one-token bucket must allow exactly once")
	}
}
