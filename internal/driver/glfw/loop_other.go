//go:build !darwin || wasm || test_web_driver

package glfw

import "time"

func (d *gLDriver) runLoop(frameInterval time.Duration) {
	eventTick := time.NewTicker(frameInterval)
	defer eventTick.Stop()
	for {
		select {
		case <-d.done:
			return
		case <-funcQueue.notifyCh():
			if d.drainFuncQueue() {
				return
			}
		case <-eventTick.C:
			d.stepFrame()
		}
	}
}
