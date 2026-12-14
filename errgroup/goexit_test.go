package errgroup

import (
	"context"
	"runtime"
	"sync/atomic"
	"testing"
	"time"
)

// A pooled callback that calls runtime.Goexit (t.FailNow does) must not strand
// the callbacks queued behind it, or Wait would hang forever.
func TestPoolSurvivesGoexit(t *testing.T) {
	g := WithContext(context.Background())
	if err := g.GOMAXPROCS(1); err != nil {
		t.Fatal(err)
	}
	var ran atomic.Int32
	g.Go(func(context.Context) error { runtime.Goexit(); return nil })
	for i := 0; i < 5; i++ {
		g.Go(func(context.Context) error { ran.Add(1); return nil })
	}
	done := make(chan struct{})
	go func() { _ = g.Wait(); close(done) }()
	select {
	case <-done:
	case <-time.After(5 * time.Second):
		t.Fatal("Wait hung after a callback called runtime.Goexit")
	}
	if ran.Load() != 5 {
		t.Fatalf("queued callbacks run = %d, want 5", ran.Load())
	}
}
