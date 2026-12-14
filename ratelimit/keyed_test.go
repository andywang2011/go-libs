package ratelimit

import (
	"errors"
	"strings"
	"testing"
	"time"
)

func TestKeyedIsolatesKeys(t *testing.T) {
	k, err := NewKeyed(1, 0)
	if err != nil {
		t.Fatal(err)
	}
	if !k.Allow("a") || k.Allow("a") {
		t.Fatal("key a: want one request per second")
	}
	if !k.Allow("b") {
		t.Fatal("key b shares a's bucket")
	}
}

func TestKeyedRejectsBadRate(t *testing.T) {
	for _, r := range []int64{0, -1} {
		if _, err := NewKeyed(r, 0); !errors.Is(err, ErrInvalidLimit) {
			t.Fatalf("rate %d: %v", r, err)
		}
	}
}

// Idle buckets are dropped, so the map does not grow with every new key.
func TestKeyedEvictsIdleBuckets(t *testing.T) {
	k, _ := NewKeyed(1000, 10)
	for i := range 100 {
		k.Allow(strings.Repeat("k", i+1))
		if i%10 == 9 {
			time.Sleep(20 * time.Millisecond)
		}
	}
	if n := k.Len(); n > 10 {
		t.Fatalf("%d buckets kept, cap 10", n)
	}
}

// Past maxKeys, new keys share the overflow bucket instead of growing memory.
func TestKeyedOverflowShared(t *testing.T) {
	k, _ := NewKeyed(1, 2)
	k.Allow("a")
	k.Allow("b")
	if !k.Allow("c") || k.Allow("d") {
		t.Fatal("new keys past the cap must share one overflow bucket")
	}
	if k.Len() != 2 {
		t.Fatalf("len = %d", k.Len())
	}
}
