//go:build darwin && !wasm && !test_web_driver

package glfw

import (
	"os"
	"sync"
	"sync/atomic"
	"time"

	"github.com/go-gl/glfw/v3.4/glfw"
)

const (
	darwinPollLoopEnv       = "FYNE_DARWIN_POLL_LOOP"
	maxRetainedMainQueueCap = 1024
)

// mainQueue carries functions to the macOS main loop until the loop stops.
//
// Checking whether the loop has stopped and queuing a function must be one
// step: a function queued after the loop's last look at the queue, but before
// it said it had stopped, was never run and never answered, so a caller of
// DoAndWait waited forever. The lifecycle's event goroutine was such a caller
// when it handed over the OnStopped hook, and Run then waited on that
// goroutine in WaitForEvents, so the process never exited.
//
// Using a mutex-guarded slice directly (instead of an unbounded forwarding
// goroutine) lets prepareWait clear wakePending atomically against post and
// signalQuit, avoiding any lost wakeup when sleeping in CFRunLoop.
type mainQueue struct {
	mu          sync.Mutex
	stopped     bool
	done        bool
	items       []funcData
	head        int
	notify      chan struct{}
	wakeEnabled bool
	wakePending bool
	wakeFn      func()
	wakeMu      sync.RWMutex
	wakeActive  atomic.Bool
}

func newMainQueue() *mainQueue {
	return &mainQueue{
		notify: make(chan struct{}, 1),
	}
}

// post queues fn, and reports false, queuing nothing, once stop has run.
func (q *mainQueue) post(fn funcData) bool {
	q.mu.Lock()
	if q.stopped {
		q.mu.Unlock()
		return false
	}
	q.items = append(q.items, fn)
	select {
	case q.notify <- struct{}{}:
	default:
	}
	shouldWake := q.wakeEnabled && !q.wakePending
	if shouldWake {
		q.wakePending = true
	}
	wake := q.wakeFn
	q.mu.Unlock()

	if shouldWake && wake != nil {
		q.invokeWake(wake)
	}
	return true
}

func (q *mainQueue) pop() (funcData, bool) {
	q.mu.Lock()
	if q.head >= len(q.items) {
		q.mu.Unlock()
		return funcData{}, false
	}
	fn := q.items[q.head]
	q.items[q.head] = funcData{} // release closure references for GC
	q.head++
	if q.head == len(q.items) {
		if cap(q.items) > maxRetainedMainQueueCap {
			q.items = nil
		} else {
			q.items = q.items[:0]
		}
		q.head = 0
	}
	q.mu.Unlock()
	return fn, true
}

func (q *mainQueue) enableWake(fn func()) {
	q.wakeMu.Lock()
	q.mu.Lock()
	q.wakeFn = fn
	q.wakeEnabled = true
	q.wakePending = false
	q.wakeActive.Store(true)
	q.mu.Unlock()
	q.wakeMu.Unlock()
}

func (q *mainQueue) disableWake() {
	q.wakeMu.Lock()
	q.wakeActive.Store(false)
	q.mu.Lock()
	q.wakeEnabled = false
	q.wakeFn = nil
	q.mu.Unlock()
	q.wakeMu.Unlock()
}

func (q *mainQueue) invokeWake(wake func()) {
	q.wakeMu.RLock()
	if q.wakeActive.Load() {
		wake()
	}
	q.wakeMu.RUnlock()
}

// prepareWait reports whether the main loop can safely sleep in the OS run loop.
// It clears wakePending only when the queue is empty and shutdown has not started,
// closing any lost-wakeup race with post or signalQuit.
func (q *mainQueue) prepareWait() bool {
	q.mu.Lock()
	if q.head < len(q.items) || q.stopped || q.done {
		q.mu.Unlock()
		return false
	}
	q.wakePending = false
	q.mu.Unlock()
	return true
}

// signalQuit marks shutdown in progress and wakes a sleeping OS run loop.
func (q *mainQueue) signalQuit() {
	q.mu.Lock()
	q.done = true
	shouldWake := q.wakeEnabled && !q.wakePending
	if shouldWake {
		q.wakePending = true
	}
	wake := q.wakeFn
	q.mu.Unlock()

	if shouldWake && wake != nil {
		q.invokeWake(wake)
	}
}

// stop refuses further functions, then answers every caller still waiting on
// one queued before, without running it: GLFW has terminated, and what was
// queued may touch it (a second Quit closing the windows again panics). A
// function refused after this runs on its caller, as before the queue had a
// stop of its own.
func (q *mainQueue) stop() {
	q.mu.Lock()
	q.stopped = true
	remaining := q.items[q.head:]
	q.items = nil
	q.head = 0
	q.mu.Unlock()

	for _, f := range remaining {
		if f.done != nil {
			f.done <- struct{}{}
		}
	}
}

func useDarwinPollLoop() bool {
	return os.Getenv(darwinPollLoopEnv) == "1"
}

// drainFuncQueue runs queued main-thread functions until the queue is empty or
// d.done is closed. It reports true when shutdown has been signaled.
func (d *gLDriver) drainFuncQueue() bool {
	for {
		select {
		case <-d.done:
			return true
		default:
		}
		f, ok := funcQueue.pop()
		if !ok {
			return false
		}
		f.f()
		if f.done != nil {
			f.done <- struct{}{}
		}
	}
}

func (d *gLDriver) runPollLoop(frameInterval time.Duration) {
	eventTick := time.NewTicker(frameInterval)
	defer eventTick.Stop()
	for {
		if d.drainFuncQueue() {
			return
		}
		select {
		case <-d.done:
			return
		case <-funcQueue.notify:
			if d.drainFuncQueue() {
				return
			}
		case <-eventTick.C:
			d.stepFrame()
		}
	}
}

func (d *gLDriver) runLoop(frameInterval time.Duration) {
	if useDarwinPollLoop() {
		d.runPollLoop(frameInterval)
		return
	}

	funcQueue.enableWake(glfw.PostEmptyEvent)
	defer funcQueue.disableWake()

	nextTick := time.Now().Add(frameInterval)
	for {
		if d.drainFuncQueue() {
			return
		}

		now := time.Now()
		if !now.Before(nextTick) {
			d.stepFrame()
			nextTick = nextTick.Add(frameInterval)
			if !nextTick.After(now) {
				nextTick = now.Add(frameInterval)
			}
			if d.drainFuncQueue() {
				return
			}
		}

		remaining := time.Until(nextTick)
		if remaining > 0 && funcQueue.prepareWait() {
			// Sleep inside Cocoa's CFRunLoop (NSApp nextEventMatchingMask:untilDate:)
			// so Accessibility IPCs and dispatch_get_main_queue blocks are serviced
			// immediately instead of waiting for the next 60 Hz tick.
			glfw.WaitEventsTimeout(remaining.Seconds())
		}
	}
}
