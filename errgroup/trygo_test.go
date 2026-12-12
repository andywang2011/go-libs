package errgroup

import (
	"context"
	"testing"
)

// S-108: TryGo refuses instead of blocking, so callbacks can submit work safely.
func TestS108_TryGoRefusesWhenQueueIsFull(t *testing.T) {
	g := WithContext(context.Background(), WithQueueLimit(1))
	if err := g.GOMAXPROCS(1); err != nil {
		t.Fatal(err)
	}
	release := make(chan struct{})
	block := func(context.Context) error { <-release; return nil }
	first, second := g.TryGo(block), g.TryGo(block)
	if !first || !second {
		t.Fatal("a free worker and a free queue slot must accept")
	}
	if g.TryGo(block) {
		t.Fatal("TryGo must refuse when the queue is full")
	}
	close(release)
	if err := g.Wait(); err != nil {
		t.Fatal(err)
	}
}

func TestS108_TryGoWithoutPoolAlwaysRuns(t *testing.T) {
	g := WithCancel(context.Background())
	ran := make(chan struct{})
	if !g.TryGo(func(context.Context) error { close(ran); return nil }) {
		t.Fatal("TryGo refused without a pool")
	}
	<-ran
	if err := g.Wait(); err != nil {
		t.Fatal(err)
	}
}
