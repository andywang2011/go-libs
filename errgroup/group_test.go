package errgroup

import (
	"context"
	"errors"
	"strings"
	"sync"
	"testing"
	"time"
)

func TestGroup_ZeroValue(t *testing.T) {
	g := Group{}
	g.Go(func(context.Context) error { return nil })
	if err := g.Wait(); err != nil {
		t.Errorf("Wait() = %v", err)
	}
}

func TestGroup_WithContext(t *testing.T) {
	g := WithContext(context.Background())
	g.Go(func(ctx context.Context) error {
		select {
		case <-ctx.Done():
			return ctx.Err()
		default:
			return nil
		}
	})
	if err := g.Wait(); err != nil {
		t.Errorf("Wait() = %v", err)
	}
}

func TestGroup_WithCancel(t *testing.T) {
	g := WithCancel(context.Background())
	g.Go(func(ctx context.Context) error { return nil })
	if err := g.Wait(); err != nil {
		t.Errorf("Wait() = %v", err)
	}
}

func TestGroup_FirstErrorWins(t *testing.T) {
	wantErr := errors.New("first")
	g := WithCancel(context.Background())
	var order []int
	var mu sync.Mutex
	g.Go(func(ctx context.Context) error {
		mu.Lock()
		order = append(order, 1)
		mu.Unlock()
		return wantErr
	})
	g.Go(func(ctx context.Context) error {
		<-ctx.Done()
		mu.Lock()
		order = append(order, 2)
		mu.Unlock()
		return nil
	})
	err := g.Wait()
	if err != wantErr {
		t.Errorf("Wait() = %v, want %v", err, wantErr)
	}
	if len(order) < 1 {
		t.Error("expected at least one task to run")
	}
}

func TestGroup_PanicRecovered(t *testing.T) {
	g := WithCancel(context.Background())
	g.Go(func(ctx context.Context) error {
		panic("test panic")
	})
	err := g.Wait()
	if err == nil {
		t.Fatal("Wait() expected error from panic")
	}
	var pe *PanicError
	if !errors.As(err, &pe) {
		t.Fatalf("Wait() = %T %v, want *PanicError", err, err)
	}
	if pe.Error() != "errgroup: panic recovered: test panic" {
		t.Errorf("Error() = %q", pe.Error())
	}
	if strings.Contains(pe.Error(), "goroutine") {
		t.Errorf("Error() must not include stack: %q", pe.Error())
	}
	if len(pe.Stack()) == 0 || !strings.Contains(string(pe.Stack()), "goroutine") {
		t.Errorf("Stack() missing goroutine dump")
	}
}

func TestGroup_GOMAXPROCS_RejectsZero(t *testing.T) {
	g := Group{}
	if err := g.GOMAXPROCS(0); err == nil {
		t.Error("GOMAXPROCS(0) should return error")
	}
}

func TestGroup_GOMAXPROCS_TasksRun(t *testing.T) {
	g := Group{}
	_ = g.GOMAXPROCS(2)
	var n int
	var mu sync.Mutex
	for i := 0; i < 3; i++ {
		g.Go(func(ctx context.Context) error {
			mu.Lock()
			n++
			mu.Unlock()
			return nil
		})
	}
	if err := g.Wait(); err != nil {
		t.Errorf("Wait() = %v", err)
	}
	if n != 3 {
		t.Errorf("ran %d tasks, want 3", n)
	}
}

func TestGroup_CancelStopsWaitingTasks(t *testing.T) {
	g := WithCancel(context.Background())
	started := make(chan struct{})
	g.Go(func(ctx context.Context) error {
		close(started)
		return errors.New("fail fast")
	})
	g.Go(func(ctx context.Context) error {
		<-started
		select {
		case <-ctx.Done():
			return ctx.Err()
		case <-time.After(time.Second):
			return errors.New("task should have been cancelled")
		}
	})
	err := g.Wait()
	if err == nil {
		t.Fatal("expected error")
	}
}

func TestGroup_GOMAXPROCS_LimitsConcurrentWorkers(t *testing.T) {
	g := Group{}
	_ = g.GOMAXPROCS(1)
	var active, maxActive int
	var mu sync.Mutex
	for i := 0; i < 3; i++ {
		g.Go(func(ctx context.Context) error {
			mu.Lock()
			active++
			if active > maxActive {
				maxActive = active
			}
			mu.Unlock()
			time.Sleep(20 * time.Millisecond)
			mu.Lock()
			active--
			mu.Unlock()
			return nil
		})
	}
	if err := g.Wait(); err != nil {
		t.Fatalf("Wait: %v", err)
	}
	if maxActive > 1 {
		t.Fatalf("max concurrent workers = %d, want 1", maxActive)
	}
}

func TestGroup_ConcurrentGo_NoRace(t *testing.T) {
	g := Group{}
	_ = g.GOMAXPROCS(2)
	var wg sync.WaitGroup
	for i := 0; i < 10; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			g.Go(func(ctx context.Context) error { return nil })
		}()
	}
	wg.Wait()
	if err := g.Wait(); err != nil {
		t.Errorf("Wait() = %v", err)
	}
}

func TestPanicError_UnwrapErrorValue(t *testing.T) {
	sentinel := errors.New("boom")
	g := WithCancel(context.Background())
	g.Go(func(ctx context.Context) error { panic(sentinel) })
	if err := g.Wait(); !errors.Is(err, sentinel) {
		t.Fatalf("errors.Is = false for %v", err)
	}
}

func TestPanicError_UnwrapNonErrorValue(t *testing.T) {
	if (&PanicError{Value: "text"}).Unwrap() != nil {
		t.Error("Unwrap of non-error value should be nil")
	}
}

func TestPanicError_StackReturnsCopyAndNilSafe(t *testing.T) {
	pe := &PanicError{Value: "x", stack: []byte("goroutine 1")}
	s := pe.Stack()
	s[0] = 'X'
	if string(pe.Stack()) != "goroutine 1" {
		t.Error("Stack() must return a copy")
	}
	var nilPE *PanicError
	if nilPE.Stack() != nil {
		t.Error("nil receiver Stack() should be nil")
	}
}

// S-108: with the pool full, an overflow task must start as soon as a worker is
// free, without anyone calling Wait.
func TestGroup_GOMAXPROCS_OverflowTaskRunsWhenWorkerFrees(t *testing.T) {
	g := Group{}
	if err := g.GOMAXPROCS(1); err != nil {
		t.Fatal(err)
	}
	release := make(chan struct{})
	ran := make(chan int, 3)
	g.Go(func(context.Context) error { <-release; ran <- 1; return nil })
	g.Go(func(context.Context) error { ran <- 2; return nil })
	g.Go(func(context.Context) error { ran <- 3; return nil })

	close(release)
	seen := map[int]bool{}
	timeout := time.After(2 * time.Second)
	for len(seen) < 3 {
		select {
		case n := <-ran:
			seen[n] = true
		case <-timeout:
			t.Fatalf("overflow tasks did not run before Wait; ran=%v", seen)
		}
	}
	if err := g.Wait(); err != nil {
		t.Fatal(err)
	}
}

// S-108: a second GOMAXPROCS call must not be silently ignored.
func TestGroup_GOMAXPROCS_SecondCallReturnsError(t *testing.T) {
	g := Group{}
	if err := g.GOMAXPROCS(1); err != nil {
		t.Fatal(err)
	}
	if err := g.GOMAXPROCS(8); err == nil {
		t.Fatal("second GOMAXPROCS call must return an error")
	}
	_ = g.Wait()
}

func TestGroup_GOMAXPROCS_AfterGoReturnsError(t *testing.T) {
	g := Group{}
	g.Go(func(context.Context) error { return nil })
	if err := g.GOMAXPROCS(2); err == nil {
		t.Fatal("GOMAXPROCS after Go must return an error")
	}
	_ = g.Wait()
}

func TestGroup_GOMAXPROCS_ManyTasksRespectLimit(t *testing.T) {
	g := Group{}
	if err := g.GOMAXPROCS(3); err != nil {
		t.Fatal(err)
	}
	var mu sync.Mutex
	var active, maxActive, done int
	for i := 0; i < 60; i++ {
		g.Go(func(context.Context) error {
			mu.Lock()
			active++
			if active > maxActive {
				maxActive = active
			}
			mu.Unlock()
			time.Sleep(time.Millisecond)
			mu.Lock()
			active--
			done++
			mu.Unlock()
			return nil
		})
	}
	if err := g.Wait(); err != nil {
		t.Fatal(err)
	}
	if done != 60 {
		t.Fatalf("done = %d, want 60", done)
	}
	if maxActive > 3 {
		t.Fatalf("max concurrency = %d, want <= 3", maxActive)
	}
}

// A task that submits a child and returns must not need Wait to get the child run.
func TestGroup_GOMAXPROCS_ParentSubmitsChild(t *testing.T) {
	g := Group{}
	_ = g.GOMAXPROCS(1)
	childRan := make(chan struct{})
	g.Go(func(context.Context) error {
		g.Go(func(context.Context) error { close(childRan); return nil })
		return nil
	})
	select {
	case <-childRan:
	case <-time.After(2 * time.Second):
		t.Fatal("child task never ran")
	}
	if err := g.Wait(); err != nil {
		t.Fatal(err)
	}
}

func TestGroup_GOMAXPROCS_PanicInQueuedTaskKeepsWorkerAlive(t *testing.T) {
	g := Group{}
	_ = g.GOMAXPROCS(1)
	ran := make(chan struct{})
	g.Go(func(context.Context) error { return nil })
	g.Go(func(context.Context) error { panic("boom") })
	g.Go(func(context.Context) error { close(ran); return nil })
	err := g.Wait()
	var pe *PanicError
	if !errors.As(err, &pe) {
		t.Fatalf("Wait = %v, want PanicError", err)
	}
	select {
	case <-ran:
	default:
		t.Fatal("task after the panic did not run")
	}
}

func TestGroup_GOMAXPROCS_IdlePoolLeavesNoWorkers(t *testing.T) {
	g := Group{}
	_ = g.GOMAXPROCS(2)
	for i := 0; i < 5; i++ {
		g.Go(func(context.Context) error { return nil })
	}
	_ = g.Wait()
	deadline := time.Now().Add(2 * time.Second)
	for {
		g.mu.Lock()
		r, q := g.running, len(g.queue)
		g.mu.Unlock()
		if r == 0 && q == 0 {
			return
		}
		if time.Now().After(deadline) {
			t.Fatalf("running=%d queue=%d after Wait", r, q)
		}
		time.Sleep(time.Millisecond)
	}
}

func TestGroup_GOMAXPROCS_FullQueueBlocksGo(t *testing.T) {
	g := Group{maxQueue: 2}
	if err := g.GOMAXPROCS(1); err != nil {
		t.Fatal(err)
	}
	release := make(chan struct{})
	var ran int32
	var mu sync.Mutex
	task := func(context.Context) error {
		mu.Lock()
		ran++
		mu.Unlock()
		return nil
	}
	g.Go(func(context.Context) error { <-release; return task(nil) }) // occupies the worker
	g.Go(task)                                                        // queue 1/2
	g.Go(task)                                                        // queue 2/2

	returned := make(chan struct{})
	go func() {
		g.Go(task) // queue full: must block
		close(returned)
	}()
	select {
	case <-returned:
		t.Fatal("Go returned while the queue was full")
	case <-time.After(50 * time.Millisecond):
	}

	close(release)
	select {
	case <-returned:
	case <-time.After(2 * time.Second):
		t.Fatal("blocked Go never returned after the queue drained")
	}
	if err := g.Wait(); err != nil {
		t.Fatal(err)
	}
	mu.Lock()
	defer mu.Unlock()
	if ran != 4 {
		t.Fatalf("ran = %d, want 4", ran)
	}
}
