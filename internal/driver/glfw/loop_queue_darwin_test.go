//go:build darwin && !wasm && !test_web_driver && !no_glfw && !mobile

package glfw

import (
	"image"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"fyne.io/fyne/v2"
)

// TestMainQueue_WakeCoalescesAndDisablesBeforeTerminate checks that bursts of
// post calls trigger at most one wake while pending, prepareWait re-arms wakes
// only when empty, and disableWake waits for an in-flight wake callback to
// finish before returning.
func TestMainQueue_WakeCoalescesAndDisablesBeforeTerminate(t *testing.T) {
	q := newMainQueue()
	var wakes atomic.Int32

	q.enableWake(func() {
		wakes.Add(1)
	})

	if !q.prepareWait() {
		t.Fatal("prepareWait returned false on empty queue")
	}
	for i := 0; i < 100; i++ {
		if !q.post(funcData{f: func() {}}) {
			t.Fatal("post rejected before stop")
		}
	}
	if got := wakes.Load(); got != 1 {
		t.Fatalf("expected 1 coalesced wake for burst, got %d", got)
	}
	if q.prepareWait() {
		t.Fatal("prepareWait returned true while items were queued")
	}
	for {
		if _, ok := q.pop(); !ok {
			break
		}
	}
	if !q.prepareWait() {
		t.Fatal("prepareWait returned false after draining")
	}
	q.signalQuit()
	if got := wakes.Load(); got != 2 {
		t.Fatalf("expected signalQuit to wake loop once, got %d total wakes", got)
	}
	if q.prepareWait() {
		t.Fatal("prepareWait returned true after signalQuit")
	}

	// Deterministically force an in-flight wake to overlap disableWake.
	q2 := newMainQueue()
	entered := make(chan struct{})
	release := make(chan struct{})
	var terminated atomic.Bool
	var racedAfterTerminate atomic.Bool

	q2.enableWake(func() {
		close(entered)
		<-release
		if terminated.Load() {
			racedAfterTerminate.Store(true)
		}
	})

	postDone := make(chan struct{})
	go func() {
		defer close(postDone)
		q2.post(funcData{f: func() {}})
	}()

	<-entered

	disableDone := make(chan struct{})
	go func() {
		defer close(disableDone)
		q2.disableWake()
		terminated.Store(true)
	}()

	select {
	case <-disableDone:
		t.Fatal("disableWake returned while wake callback was still in flight")
	case <-time.After(20 * time.Millisecond):
	}

	close(release)
	<-disableDone
	<-postDone
	q2.stop()

	if racedAfterTerminate.Load() {
		t.Fatal("wake callback ran after disableWake returned")
	}
}

func TestMainQueue_RingBufferBoundedWithBacklog(t *testing.T) {
	q := newMainQueue()

	// Keep a steady backlog of 2 items across 100,000 post/pop pairs.
	var seq int
	q.post(funcData{f: func() { seq = 0 }})
	q.post(funcData{f: func() { seq = 1 }})
	for i := 2; i < 100002; i++ {
		f, ok := q.pop()
		if !ok {
			t.Fatalf("unexpected empty queue at step %d", i)
		}
		f.f()
		if seq != i-2 {
			t.Fatalf("out-of-order pop: got %d, want %d", seq, i-2)
		}
		val := i
		q.post(funcData{f: func() { seq = val }})
	}
	if cap(q.items) > initialMainQueueCap {
		t.Fatalf("ring buffer grew under constant backlog: cap=%d, want <= %d", cap(q.items), initialMainQueueCap)
	}

	// Spike beyond maxRetainedMainQueueCap, then drain back to a small backlog and verify shrink.
	for i := 0; i < maxRetainedMainQueueCap*2; i++ {
		q.post(funcData{f: func() {}})
	}
	for q.count > 2 {
		if _, ok := q.pop(); !ok {
			t.Fatal("unexpected empty queue during drain")
		}
	}
	if cap(q.items) > maxRetainedMainQueueCap {
		t.Fatalf("ring buffer did not shrink after burst: cap=%d, want <= %d", cap(q.items), maxRetainedMainQueueCap)
	}

	// Ensure stop() answers wrapped items cleanly.
	var wrappedDone []chan struct{}
	for i := 0; i < 5; i++ {
		done := make(chan struct{}, 1)
		wrappedDone = append(wrappedDone, done)
		q.post(funcData{f: func() {}, done: done})
	}
	q.stop()
	for i, ch := range wrappedDone {
		select {
		case <-ch:
		default:
			t.Fatalf("wrapped item %d waiter was not answered by stop()", i)
		}
	}
}

func TestDarwinPollLoopEnvKillSwitch(t *testing.T) {
	t.Setenv(darwinPollLoopEnv, "")
	if useDarwinPollLoop() {
		t.Fatal("expected CFRunLoop wait by default when env var is unset")
	}

	t.Setenv(darwinPollLoopEnv, "0")
	if useDarwinPollLoop() {
		t.Fatal("expected CFRunLoop wait when env var is 0")
	}

	t.Setenv(darwinPollLoopEnv, "1")
	if !useDarwinPollLoop() {
		t.Fatal("expected poll loop fallback when FYNE_DARWIN_POLL_LOOP=1")
	}
}

func TestDarwinLoop_FramesNotStarvedBySelfReposting(t *testing.T) {
	var ticks atomic.Int32
	anim := fyne.NewAnimation(2*time.Second, func(float32) {
		ticks.Add(1)
	})
	runOnMain(func() {
		d.StartAnimation(anim)
	})
	defer runOnMain(func() {
		d.StopAnimation(anim)
	})

	var stopRepost atomic.Bool
	var wg sync.WaitGroup
	wg.Add(1)
	var repost func()
	repost = func() {
		if stopRepost.Load() {
			wg.Done()
			return
		}
		runOnMainWithWait(repost, false)
	}
	runOnMainWithWait(repost, false)

	deadline := time.Now().Add(500 * time.Millisecond)
	for time.Now().Before(deadline) && ticks.Load() < 3 {
		time.Sleep(10 * time.Millisecond)
	}
	stopRepost.Store(true)
	wg.Wait()

	if got := ticks.Load(); got < 3 {
		t.Fatalf("frame loop starved by self-reposting callbacks: got %d ticks in 500ms, want >= 3", got)
	}
}

func TestDarwinLoop_BackgroundPostDoesNotStealGLFWError(t *testing.T) {
	w := createWindow("GLFW Error Isolation")
	defer w.Close()

	img := image.NewRGBA(image.Rect(0, 0, 16, 16))
	var ticks atomic.Int32
	var stop atomic.Bool
	var panicked atomic.Value
	var wg sync.WaitGroup

	// Trigger SetIcon inside stepFrame animation ticks, where wakePending is false
	// after WaitEventsTimeout wakes on timeout and SetIcon unconditionally emits
	// GLFW_FEATURE_UNAVAILABLE before go-gl/glfw drains lastError.
	anim := fyne.NewAnimation(2*time.Second, func(float32) {
		if w.viewport != nil {
			w.viewport.SetIcon([]image.Image{img})
		}
		ticks.Add(1)
	})
	runOnMain(func() {
		d.StartAnimation(anim)
	})
	defer runOnMain(func() {
		d.StopAnimation(anim)
	})

	wg.Add(1)
	go func() {
		defer wg.Done()
		defer func() {
			if r := recover(); r != nil {
				panicked.Store(r)
			}
		}()
		for !stop.Load() {
			runOnMainWithWait(func() {}, false)
			time.Sleep(100 * time.Microsecond)
		}
	}()

	deadline := time.Now().Add(1 * time.Second)
	for time.Now().Before(deadline) && ticks.Load() < 30 && panicked.Load() == nil {
		time.Sleep(10 * time.Millisecond)
	}
	stop.Store(true)
	wg.Wait()

	if r := panicked.Load(); r != nil {
		t.Fatalf("background fyne.Do panicked (stolen GLFW error): %v", r)
	}
	if got := ticks.Load(); got < 10 {
		t.Fatalf("expected at least 10 SetIcon ticks during stress run, got %d", got)
	}
}
