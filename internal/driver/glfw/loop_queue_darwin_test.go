//go:build darwin && !wasm && !test_web_driver && !no_glfw && !mobile

package glfw

import (
	"sync"
	"sync/atomic"
	"testing"
	"time"
)

// TestMainQueue_WakeCoalescesAndDisablesBeforeTerminate checks that bursts of
// post calls trigger at most one wake while pending, prepareWait re-arms wakes
// only when empty, and disableWake waits for all in-flight wake callbacks to
// finish so GLFW termination can never race with PostEmptyEvent.
func TestMainQueue_WakeCoalescesAndDisablesBeforeTerminate(t *testing.T) {
	q := newMainQueue()
	var wakes atomic.Int32
	var terminated atomic.Bool
	var racedAfterTerminate atomic.Bool

	q.enableWake(func() {
		wakes.Add(1)
		if terminated.Load() {
			racedAfterTerminate.Store(true)
		}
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

	// Race concurrent posters against disableWake + simulated Terminate.
	q2 := newMainQueue()
	var wg sync.WaitGroup
	q2.enableWake(func() {
		if terminated.Load() {
			racedAfterTerminate.Store(true)
		}
	})
	for i := 0; i < 32; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for j := 0; j < 200; j++ {
				q2.post(funcData{f: func() {}})
				q2.prepareWait()
			}
		}()
	}
	time.Sleep(time.Millisecond)
	q2.disableWake()
	terminated.Store(true)
	wg.Wait()
	q2.stop()

	if racedAfterTerminate.Load() {
		t.Fatal("wake callback ran after disableWake returned")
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
