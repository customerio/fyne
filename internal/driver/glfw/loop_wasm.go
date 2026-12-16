//go:build wasm || test_web_driver

package glfw

import (
	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/internal/driver/glfw/browser"
	"fyne.io/fyne/v2/internal/painter/gl/webgl"
)

func (d *gLDriver) initGLFW() {
	err := browser.Init(webgl.ContextWatcher)
	if err != nil {
		fyne.LogError("failed to initialise GLFW", err)
		return
	}
}

func (d *gLDriver) pollEvents() {
	browser.PollEvents() // This call blocks while window is being resized, which prevents freeDirtyTextures from being called
}

func (d *gLDriver) Terminate() {
	browser.Terminate()
}
