//go:build darwin && !wasm && !test_web_driver

package glfw

import (
	"time"

	"github.com/go-gl/glfw/v3.4/glfw"
)

func (d *gLDriver) runLoop(frameInterval time.Duration) {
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
