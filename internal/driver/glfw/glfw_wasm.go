//go:build wasm || test_web_driver

package glfw

import "fyne.io/fyne/v2/internal/driver/glfw/browser"

func initWindowHints() {
	// Request an alpha channel so the WebGL canvas framebuffer is RGBA.
	browser.WindowHint(browser.AlphaBits, 8)
}
