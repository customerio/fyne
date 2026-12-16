//go:build wasm

package glfw

import (
	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/internal/driver"
	"fyne.io/fyne/v2/internal/driver/glfw/browser"
)

// updateAccessibility runs on every focus change and after every repaint,
// because Tab and overlays move focus without the canvas's OnFocus, so it
// diffs the page's mirror and speaks only when the focused object or its
// description changed.
func (w *window) updateAccessibility() {
	view := w.view()
	if view == nil {
		return
	}
	if !w.mirrorHandled {
		w.mirrorHandled = true
		view.SetMirrorHandlers(w.focusMirrored, w.activateMirrored)
	}

	focused := w.canvas.Focused()
	view.SetMirror(w.mirrorNodes(), focused)

	name, speech := describeFocus(focused)
	moved := focused != w.announcedFocus
	if !moved && name == w.focusName && speech == w.focusSpeech {
		return
	}
	w.announcedFocus, w.focusName, w.focusSpeech = focused, name, speech
	view.SetFocus(browser.Focus{Name: name, Speech: speech, Moved: moved})
}

// mirrorNodes lists the accessible objects of the content, menu and overlays,
// in that order, with bounds in framebuffer pixels.
func (w *window) mirrorNodes() []browser.MirrorNode {
	scale := w.canvas.Scale()
	nodes := w.mirrored[:0]
	visit := func(n driver.AccessibleNode) {
		_, focusable := n.Object.(fyne.Focusable)
		disabled := false
		if d, ok := n.Object.(fyne.Disableable); ok {
			disabled = d.Disabled()
		}
		nodes = append(nodes, browser.MirrorNode{
			Key:       n.Object,
			Role:      string(n.Role),
			Label:     n.Label,
			X:         n.Position.X * scale,
			Y:         n.Position.Y * scale,
			Width:     n.Size.Width * scale,
			Height:    n.Size.Height * scale,
			Focusable: focusable,
			Disabled:  disabled,
		})
	}
	for _, tree := range w.canvas.ObjectTrees() {
		driver.WalkAccessible(tree, visit)
	}
	clear(nodes[len(nodes):cap(nodes)])
	w.mirrored = nodes
	return nodes
}

// focusMirrored focuses the object behind a mirror element that an assistive
// technology focused.
func (w *window) focusMirrored(key any) {
	runOnMain(func() {
		if f, ok := key.(fyne.Focusable); ok && !isDisabled(key) && w.canvas.Focused() != f {
			w.canvas.Focus(f)
		}
	})
}

// activateMirrored focuses and taps the object behind a mirror element that
// an assistive technology clicked, at the object's centre.
func (w *window) activateMirrored(key any) {
	runOnMain(func() {
		obj, ok := key.(fyne.CanvasObject)
		if !ok || isDisabled(key) {
			return
		}
		if f, ok := obj.(fyne.Focusable); ok && w.canvas.Focused() != f {
			w.canvas.Focus(f)
		}
		t, ok := obj.(fyne.Tappable)
		if !ok {
			return
		}
		centre := fyne.NewPos(obj.Size().Width/2, obj.Size().Height/2)
		abs := driver.AbsolutePositionForObject(obj, w.canvas.ObjectTrees()).Add(centre)
		t.Tapped(&fyne.PointEvent{Position: centre, AbsolutePosition: abs})
	})
}

func isDisabled(obj any) bool {
	d, ok := obj.(fyne.Disableable)
	return ok && d.Disabled()
}

func describeFocus(focused fyne.Focusable) (name, speech string) {
	accessible, ok := focused.(fyne.Accessible)
	if !ok {
		return "", ""
	}
	return browser.Describe(string(accessible.AccessibilityRole()), accessible.AccessibilityLabel())
}

func (w *window) cleanupAccessibilityForWindow() {
	w.announcedFocus = nil
	w.focusName, w.focusSpeech = "", ""
	clear(w.mirrored)
	w.mirrored = nil
	if view := w.view(); view != nil {
		view.SetMirror(nil, nil)
	}
}
