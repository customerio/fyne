//go:build !darwin || wasm || test_web_driver

package glfw

import (
	"sync"
	"time"

	"fyne.io/fyne/v2/internal/async"
)

// mainQueue carries functions to the main loop until the loop stops.
//
// Checking whether the loop has stopped and queuing a function must be one
// step: a function queued after the loop's last look at the queue, but before
// it said it had stopped, was never run and never answered, so a caller of
// DoAndWait waited forever. The lifecycle's event goroutine was such a caller
// when it handed over the OnStopped hook, and Run then waited on that
// goroutine in WaitForEvents, so the process never exited.
type mainQueue struct {
	mu      sync.RWMutex
	stopped bool
	ch      *async.UnboundedChan[funcData]
}

func newMainQueue() *mainQueue {
	return &mainQueue{ch: async.NewUnboundedChan[funcData]()}
}

// post queues fn, and reports false, queuing nothing, once stop has run.
func (q *mainQueue) post(fn funcData) bool {
	q.mu.RLock()
	defer q.mu.RUnlock()
	if q.stopped {
		return false
	}
	// The channel's own goroutine always takes from In, so this does not
	// hold the lock for long.
	q.ch.In() <- fn
	return true
}

func (q *mainQueue) out() <-chan funcData { return q.ch.Out() }

func (q *mainQueue) pop() (funcData, bool) {
	select {
	case f := <-q.ch.Out():
		return f, true
	default:
		return funcData{}, false
	}
}

func (*mainQueue) signalQuit() {}

// stop refuses further functions, then answers every caller still waiting on
// one queued before, without running it: GLFW has terminated, and what was
// queued may touch it (a second Quit closing the windows again panics). A
// function refused after this runs on its caller, as before the queue had a
// stop of its own.
func (q *mainQueue) stop() {
	q.mu.Lock()
	q.stopped = true
	q.mu.Unlock()

	q.ch.Close()
	// Close hands what it holds to Out and then closes it; reading until it
	// does catches every function queued before stopped was set.
	for f := range q.ch.Out() {
		if f.done != nil {
			f.done <- struct{}{}
		}
	}
}

func (d *gLDriver) runLoop(frameInterval time.Duration) {
	eventTick := time.NewTicker(frameInterval)
	defer eventTick.Stop()
	for {
		select {
		case <-d.done:
			return
		case f := <-funcQueue.out():
			f.f()
			if f.done != nil {
				f.done <- struct{}{}
			}
		case <-eventTick.C:
			d.stepFrame()
		}
	}
}
