//go:build wasm

package glfw

import (
	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/internal/driver/glfw/browser"
)

func hideVirtualKeyboard(view *browser.Window) {
	if d, ok := fyne.CurrentDevice().(*glDevice); ok {
		d.hideVirtualKeyboard(view)
	}
}

func handleKeyboard(view *browser.Window, obj fyne.Focusable) {
	isDisabled := false
	if disWid, ok := obj.(fyne.Disableable); ok {
		isDisabled = disWid.Disabled()
	}
	if obj != nil && !isDisabled {
		showVirtualKeyboard(view)
	} else {
		hideVirtualKeyboard(view)
	}
}

func showVirtualKeyboard(view *browser.Window) {
	if d, ok := fyne.CurrentDevice().(*glDevice); ok {
		d.showVirtualKeyboard(view)
	}
}
