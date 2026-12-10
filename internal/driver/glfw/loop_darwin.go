//go:build darwin && !wasm && !test_web_driver

package glfw

/*
#cgo CFLAGS: -x objective-c
#cgo LDFLAGS: -framework AppKit

void postCocoaEmptyEvent(void);
*/
import "C"

import (
	"os"
	"sync"
	"time"

	"github.com/go-gl/glfw/v3.4/glfw"
)

const (
	darwinPollLoopEnv       = "FYNE_DARWIN_POLL_LOOP"
	initialMainQueueCap     = 16
	maxRetainedMainQueueCap = 1024
)

// postEmptyEvent wakes Cocoa's CFRunLoop directly instead of calling
// go-gl/glfw's glfw.PostEmptyEvent wrapper. That wrapper invokes panicError()
// against go-gl/glfw's process-wide lastError channel, which would race with
// main-thread GLFW calls that emit accepted errors (such as SetIcon or
// GetClipboardString) and panic on arbitrary background goroutines.
func postEmptyEvent() {
	C.postCocoaEmptyEvent()
}

// mainQueue carries functions to the macOS main loop until the loop stops.
//
// Checking whether the loop has stopped and queuing a function must be one
// step: a function queued after the loop's last look at the queue, but before
// it said it had stopped, was never run and never answered, so a caller of
// DoAndWait waited forever. The lifecycle's event goroutine was such a caller
// when it handed over the OnStopped hook, and Run then waited on that
// goroutine in WaitForEvents, so the process never exited.
//
// Using a mutex-guarded ring buffer directly (instead of an unbounded
// forwarding goroutine) lets prepareWait clear wakePending atomically against
// post and signalQuit, avoiding any lost wakeup when sleeping in CFRunLoop,
// while bounding memory to peak concurrent backlog rather than cumulative posts.
type mainQueue struct {
	mu          sync.Mutex
	stopped     bool
	done        bool
	items       []funcData
	head        int
	count       int
	notify      chan struct{} // used by the FYNE_DARWIN_POLL_LOOP=1 fallback loop
	wakeEnabled bool
	wakePending bool
	wakeFn      func()
	wakeMu      sync.RWMutex
	wakeActive  bool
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
	q.pushLocked(fn)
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

func (q *mainQueue) pushLocked(fn funcData) {
	if q.count == len(q.items) {
		newCap := len(q.items) * 2
		if newCap == 0 {
			newCap = initialMainQueueCap
		}
		buf := make([]funcData, newCap)
		if q.count > 0 {
			n := copy(buf, q.items[q.head:])
			copy(buf[n:], q.items[:q.head])
		}
		q.items = buf
		q.head = 0
	}
	tail := (q.head + q.count) % len(q.items)
	q.items[tail] = fn
	q.count++
}

func (q *mainQueue) pop() (funcData, bool) {
	q.mu.Lock()
	fn, ok := q.popLocked(false)
	q.mu.Unlock()
	return fn, ok
}

func (q *mainQueue) popForPoll() (funcData, bool) {
	q.mu.Lock()
	fn, ok := q.popLocked(true)
	q.mu.Unlock()
	return fn, ok
}

func (q *mainQueue) popLocked(reNotify bool) (funcData, bool) {
	if q.count == 0 {
		return funcData{}, false
	}
	fn := q.items[q.head]
	q.items[q.head] = funcData{} // release closure references for GC
	q.head++
	if q.head == len(q.items) {
		q.head = 0
	}
	q.count--
	if q.count == 0 {
		if len(q.items) > maxRetainedMainQueueCap {
			q.items = nil
		}
		q.head = 0
	} else {
		if len(q.items) > maxRetainedMainQueueCap && q.count <= maxRetainedMainQueueCap/4 {
			buf := make([]funcData, maxRetainedMainQueueCap)
			q.copyLiveLocked(buf)
			q.items = buf
			q.head = 0
		}
		if reNotify {
			select {
			case q.notify <- struct{}{}:
			default:
			}
		}
	}
	return fn, true
}

func (q *mainQueue) copyLiveLocked(dst []funcData) {
	firstEnd := q.head + q.count
	if firstEnd > len(q.items) {
		firstEnd = len(q.items)
	}
	n := copy(dst, q.items[q.head:firstEnd])
	if n < q.count {
		copy(dst[n:], q.items[:q.count-n])
	}
}

func (q *mainQueue) enableWake(fn func()) {
	q.wakeMu.Lock()
	q.mu.Lock()
	q.wakeFn = fn
	q.wakeEnabled = true
	q.wakePending = false
	q.wakeActive = true
	q.mu.Unlock()
	q.wakeMu.Unlock()
}

func (q *mainQueue) disableWake() {
	q.wakeMu.Lock()
	q.wakeActive = false
	q.mu.Lock()
	q.wakeEnabled = false
	q.wakeFn = nil
	q.mu.Unlock()
	q.wakeMu.Unlock()
}

func (q *mainQueue) invokeWake(wake func()) {
	q.wakeMu.RLock()
	defer q.wakeMu.RUnlock()
	if q.wakeActive {
		wake()
	}
}

// prepareWait reports whether the main loop can safely sleep in the OS run loop.
// It clears wakePending only when the queue is empty and shutdown has not started,
// closing any lost-wakeup race with post or signalQuit.
func (q *mainQueue) prepareWait() bool {
	q.mu.Lock()
	if q.count > 0 || q.stopped || q.done {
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
	var remaining []funcData
	if q.count > 0 {
		remaining = make([]funcData, q.count)
		q.copyLiveLocked(remaining)
	}
	q.items = nil
	q.head = 0
	q.count = 0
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

// drainFuncQueue runs queued main-thread functions until the queue is empty,
// d.done is closed, or deadline is reached (after running at least one queued
// item so neither callbacks nor frames can starve each other).
// It reports true when shutdown has been signaled.
func (d *gLDriver) drainFuncQueue(deadline time.Time) bool {
	for i := 0; ; i++ {
		select {
		case <-d.done:
			return true
		default:
		}
		if i > 0 && !time.Now().Before(deadline) {
			return false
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
		select {
		case <-d.done:
			return
		case <-funcQueue.notify:
			if f, ok := funcQueue.popForPoll(); ok {
				f.f()
				if f.done != nil {
					f.done <- struct{}{}
				}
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

	funcQueue.enableWake(postEmptyEvent)
	defer funcQueue.disableWake()

	nextTick := time.Now().Add(frameInterval)
	for {
		if d.drainFuncQueue(nextTick) {
			return
		}

		now := time.Now()
		if !now.Before(nextTick) {
			d.stepFrame()
			nextTick = nextTick.Add(frameInterval)
			if !nextTick.After(now) {
				nextTick = now.Add(frameInterval)
			}
			if d.drainFuncQueue(nextTick) {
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
