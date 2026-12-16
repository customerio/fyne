//go:build wasm

package glfw

import (
	"regexp"
	"strings"
	"syscall/js"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/internal/driver/glfw/browser"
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
	isMacOS = strings.Contains(navigator.Get("platform").String(), "Mac")

	document := js.Global().Get("document")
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

func (*glDevice) hideVirtualKeyboard() {
	browser.BlurTextInput()
}

func (*glDevice) showVirtualKeyboard() {
	browser.FocusTextInput()
}

func connectKeyboard(c *glCanvas) {
	c.OnFocus = func(obj fyne.Focusable) {
		updateCanvasAccessibility(c)
		handleKeyboard(obj)
	}
	c.OnUnfocus = func() {
		updateCanvasAccessibility(c)
		hideVirtualKeyboard()
	}
}

func updateCanvasAccessibility(c *glCanvas) {
	if w, ok := c.context.(*window); ok {
		w.updateAccessibility()
	}
}

func isMacOSRuntime() bool {
	return isMacOS // Value depends on which OS the browser is running on.
}
