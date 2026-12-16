// Copyright 2016 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

package errgroup

import (
	"context"
	"errors"
	"fmt"
	"runtime"
	"sync"
)

// PanicError is returned when a Go callback panics.
// Error() omits the stack; use Stack() for diagnostics.
type PanicError struct {
	Value any
	stack []byte
}

// Error reports the recovered panic value. The stack is left out; use Stack for it.
func (e *PanicError) Error() string {
	return fmt.Sprintf("errgroup: panic recovered: %v", e.Value)
}

// Stack returns the goroutine stack captured at recover time.
func (e *PanicError) Stack() []byte {
	if e == nil {
		return nil
	}
	out := make([]byte, len(e.stack))
	copy(out, e.stack)
	return out
}

// Unwrap returns the panic value when it is an error.
func (e *PanicError) Unwrap() error {
	err, _ := e.Value.(error)
	return err
}

// defaultMaxQueue bounds the number of callbacks waiting for a free worker.
const defaultMaxQueue = 1024

// Group is a collection of goroutines working on subtasks of a common task.
//
// A zero Group is valid and does not cancel on error.
// Do not call Go after Wait has returned; the group is single-use.
type Group struct {
	err     error
	wg      sync.WaitGroup
	errOnce sync.Once

	// Worker pool state, guarded by mu. limit == 0 means no pool: every Go
	// starts its own goroutine.
	mu      sync.Mutex
	limit   int
	started bool // Go has been called
	running int  // live pool workers
	queue   []func(ctx context.Context) error
	// maxQueue caps queue; 0 means defaultMaxQueue. Go blocks while it is full.
	maxQueue int
	notFull  *sync.Cond

	ctx    context.Context
	cancel func()
}

// Option configures a Group at construction.
type Option func(*Group)

// WithQueueLimit sets how many callbacks may wait for a free worker of a
// GOMAXPROCS pool (default 1024). Values below 1 keep the default.
func WithQueueLimit(n int) Option {
	return func(g *Group) {
		if n > 0 {
			g.maxQueue = n
		}
	}
}

func newGroup(ctx context.Context, opts []Option) *Group {
	g := &Group{ctx: ctx}
	for _, opt := range opts {
		opt(g)
	}
	return g
}

// WithContext creates a Group whose Go callbacks receive ctx.
func WithContext(ctx context.Context, opts ...Option) *Group {
	return newGroup(ctx, opts)
}

// WithCancel creates a Group with a derived context cancelled on first error or Wait.
func WithCancel(ctx context.Context, opts ...Option) *Group {
	ctx, cancel := context.WithCancel(ctx)
	g := newGroup(ctx, opts)
	g.cancel = cancel
	return g
}

func (g *Group) do(f func(ctx context.Context) error) {
	ctx := g.ctx
	if ctx == nil {
		ctx = context.Background()
	}
	var err error
	defer func() {
		if r := recover(); r != nil {
			buf := make([]byte, 64<<10)
			buf = buf[:runtime.Stack(buf, false)]
			err = &PanicError{Value: r, stack: buf}
		}
		if err != nil {
			g.errOnce.Do(func() {
				g.err = err
				if g.cancel != nil {
					g.cancel()
				}
			})
		}
		g.wg.Done()
	}()
	err = f(ctx)
}

// GOMAXPROCS limits the number of callbacks running concurrently to n. It must
// be called at most once, before the first Go; later calls return an error
// instead of being silently ignored.
func (g *Group) GOMAXPROCS(n int) error {
	if n <= 0 {
		return errors.New("errgroup: GOMAXPROCS must be greater than 0")
	}
	g.mu.Lock()
	defer g.mu.Unlock()
	if g.limit != 0 {
		return errors.New("errgroup: GOMAXPROCS already set")
	}
	if g.started {
		return errors.New("errgroup: GOMAXPROCS must be called before Go")
	}
	g.limit = n
	return nil
}

// Go runs f in a new goroutine. When GOMAXPROCS was set, at most that many
// callbacks run at once; the rest wait in a queue of at most 1024 entries, and
// the workers start them as soon as one is free. When the queue is full, Go
// blocks until a worker takes an entry.
//
// Go blocks on a full queue even when called from inside a callback. If every
// worker is blocked in such a call, the group deadlocks. Callbacks that submit
// children must keep the number of pending children below the queue bound.
func (g *Group) Go(f func(ctx context.Context) error) {
	g.wg.Add(1)
	g.mu.Lock()
	g.started = true
	if g.limit == 0 {
		g.mu.Unlock()
		go g.do(f)
		return
	}
	if g.notFull == nil {
		g.notFull = sync.NewCond(&g.mu)
	}
	for {
		if g.running < g.limit {
			g.running++
			g.mu.Unlock()
			go g.worker(f)
			return
		}
		if len(g.queue) < g.queueCap() {
			g.queue = append(g.queue, f)
			g.mu.Unlock()
			return
		}
		g.notFull.Wait()
	}
}

// TryGo is Go without blocking: it returns false, and does not run f, when
// every worker is busy and the queue is full. Callbacks that submit more work
// to their own group should use it.
func (g *Group) TryGo(f func(ctx context.Context) error) bool {
	g.mu.Lock()
	g.started = true
	switch {
	case g.limit == 0:
		g.wg.Add(1)
		g.mu.Unlock()
		go g.do(f)
	case g.running < g.limit:
		g.wg.Add(1)
		g.running++
		if g.notFull == nil {
			g.notFull = sync.NewCond(&g.mu)
		}
		g.mu.Unlock()
		go g.worker(f)
	case len(g.queue) < g.queueCap():
		g.wg.Add(1)
		g.queue = append(g.queue, f)
		g.mu.Unlock()
	default:
		g.mu.Unlock()
		return false
	}
	return true
}

func (g *Group) queueCap() int {
	if g.maxQueue > 0 {
		return g.maxQueue
	}
	return defaultMaxQueue
}

// worker runs first, then drains the queue; it exits when the queue is empty,
// so an idle pool holds no goroutines.
//
// A callback that calls runtime.Goexit (for example t.FailNow) ends this
// goroutine early; the deferred hand-over then starts a replacement worker if
// work is still queued, so Wait cannot hang on stranded entries.
func (g *Group) worker(first func(ctx context.Context) error) {
	finished := false
	defer func() {
		if finished {
			return
		}
		g.mu.Lock()
		g.running--
		if len(g.queue) > 0 && g.running < g.limit {
			f := g.queue[0]
			g.queue[0] = nil
			g.queue = g.queue[1:]
			g.running++
			g.notFull.Signal()
			go g.worker(f)
		} else if g.notFull != nil {
			g.notFull.Signal()
		}
		g.mu.Unlock()
	}()
	g.do(first)
	for {
		g.mu.Lock()
		if len(g.queue) == 0 {
			g.running--
			finished = true
			g.mu.Unlock()
			return
		}
		f := g.queue[0]
		g.queue[0] = nil
		g.queue = g.queue[1:]
		g.notFull.Signal()
		g.mu.Unlock()
		g.do(f)
	}
}

// Wait blocks until all Go callbacks finish and returns the first error.
func (g *Group) Wait() error {
	g.wg.Wait()
	if g.cancel != nil {
		g.cancel()
	}
	return g.err
}
