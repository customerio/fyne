//go:build wasm

package glfw

import (
	"regexp"
	"syscall/js"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/internal/driver/glfw/browser"
	"fyne.io/fyne/v2/internal/goos"
)

var (
	isMobile bool
	isMacOS  bool

	setCursor func(name string)
)

func init() {
	navigator := js.Global().Get("navigator")
	isMobile = regexp.MustCompile("Android|iPhone|iPad|iPod").
		MatchString(navigator.Get("userAgent").String())
	isMacOS = goos.BrowserOnMac()

	document := js.Global().Get("document")
	if document.IsUndefined() {
		// Node.js has no page, so the package's tests run there with no cursor.
		setCursor = func(string) {}
		return
	}
	style := document.Get("body").Get("style")
	setStyleProperty := style.Get("setProperty").Call("bind", style)
	setCursor = func(name string) {
		setStyleProperty.Invoke("cursor", name)
	}
}

func (*glDevice) IsMobile() bool {
	return isMobile
}

func (*glDevice) SystemScaleForWindow(w fyne.Window) float32 {
	// Get the scale information from the web browser directly
	return float32(js.Global().Get("devicePixelRatio").Float())
}

func (*glDevice) hideVirtualKeyboard(view *browser.Window) {
	view.BlurTextInput()
}

func (*glDevice) showVirtualKeyboard(view *browser.Window) {
	view.FocusTextInput()
}

func connectKeyboard(c *glCanvas) {
	c.OnFocus = func(obj fyne.Focusable) {
		if !updateCanvasAccessibility(c) {
			handleKeyboard(canvasView(c), obj)
		}
	}
	c.OnUnfocus = func() {
		if !updateCanvasAccessibility(c) {
			hideVirtualKeyboard(canvasView(c))
		}
	}
}

// canvasView returns the browser window showing c, so the keyboard opens on
// that window's textarea.
func canvasView(c *glCanvas) *browser.Window {
	if w, ok := c.context.(*window); ok {
		return w.view()
	}
	return nil
}

// updateCanvasAccessibility reports whether the mirror is acting for an
// assistive technology, which then decides where the page's focus goes.
func updateCanvasAccessibility(c *glCanvas) (mirrorActing bool) {
	if w, ok := c.context.(*window); ok {
		w.updateAccessibility()
		return w.mirrorActing
	}
	return false
}

func isMacOSRuntime() bool {
	return isMacOS // Value depends on which OS the browser is running on.
}
