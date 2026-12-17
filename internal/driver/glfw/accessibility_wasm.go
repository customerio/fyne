//go:build wasm

package glfw

import (
	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/internal/driver"
	"fyne.io/fyne/v2/internal/driver/common"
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

	view.SetMirror(w.mirrorNodes())

	focused := w.canvas.Focused()
	name, speech := describeFocus(focused)
	moved := focused != w.announcedFocus
	if !moved && name == w.focusName && speech == w.focusSpeech {
		return
	}
	w.announcedFocus, w.focusName, w.focusSpeech = focused, name, speech
	view.SetFocus(browser.Focus{Name: name, Speech: speech, Moved: moved})
}

// mirrorNodes lists the accessible objects that take input, those of the top
// overlay when there is one and otherwise of the content and menu, with
// bounds in framebuffer pixels.
func (w *window) mirrorNodes() []browser.MirrorNode {
	scale := w.canvas.Scale()
	nodes := w.mirrored[:0]
	visit := func(n driver.AccessibleNode) {
		_, focusable := n.Object.(fyne.Focusable)
		nodes = append(nodes, browser.MirrorNode{
			Key:       n.Object,
			Role:      string(n.Role),
			Label:     n.Label,
			X:         n.Position.X * scale,
			Y:         n.Position.Y * scale,
			Width:     n.Size.Width * scale,
			Height:    n.Size.Height * scale,
			Focusable: focusable,
			Disabled:  isDisabled(n.Object),
			Text:      mirrorText(n, scale),
		})
	}
	driver.WalkAccessibleLayers(visit, w.canvas.Overlays().Top(), w.canvas.Content(), w.canvas.menu)
	clear(nodes[len(nodes):cap(nodes)])
	w.mirrored = nodes
	return nodes
}

func mirrorText(n driver.AccessibleNode, scale float32) browser.MirrorText {
	text, ok := common.TextOf(n.Object)
	if !ok {
		return browser.MirrorText{}
	}
	align := "start"
	switch text.Text.Alignment {
	case fyne.TextAlignCenter:
		align = "center"
	case fyne.TextAlignTrailing:
		align = "end"
	}
	at := n.Origin.Add(text.Position).Subtract(n.Position)
	return browser.MirrorText{
		X:          at.X * scale,
		Y:          at.Y * scale,
		Width:      text.Text.Size().Width * scale,
		FontSize:   text.Text.TextSize * scale,
		LineHeight: text.LineHeight * scale,
		Align:      align,
	}
}

// reachable finds key's object as the mirror would now, so an assistive
// technology's event that arrives late can't reach something hidden, disabled
// or covered by an overlay since.
func (w *window) reachable(key any) (driver.AccessibleNode, bool) {
	var found driver.AccessibleNode
	ok := false
	driver.WalkAccessibleLayers(func(n driver.AccessibleNode) {
		if !ok && n.Object == key {
			found, ok = n, true
		}
	}, w.canvas.Overlays().Top(), w.canvas.Content(), w.canvas.menu)
	return found, ok && !isDisabled(key)
}

// focusMirrored focuses the object behind a mirror element that an assistive
// technology focused, leaving the page's focus on that element because moving
// it to the textarea would pull the screen reader's cursor away.
func (w *window) focusMirrored(key any) {
	runOnMain(func() {
		f, ok := key.(fyne.Focusable)
		if !ok || w.canvas.Focused() == f {
			return
		}
		if _, ok := w.reachable(key); !ok {
			return
		}
		w.mirrorActing = true
		w.canvas.Focus(f)
		w.mirrorActing = false
	})
}

// activateMirrored focuses and taps the object behind a mirror element that
// an assistive technology clicked, at the middle of its text or else of the
// object, and only then focuses or blurs the textarea for the canvas's focus,
// so a tap that clears focus leaves no virtual keyboard open.
func (w *window) activateMirrored(key any) {
	runOnMain(func() {
		n, ok := w.reachable(key)
		if !ok {
			return
		}
		obj := n.Object
		w.mirrorActing = true
		if f, ok := obj.(fyne.Focusable); ok && w.canvas.Focused() != f {
			w.canvas.Focus(f)
		}
		if t, ok := obj.(fyne.Tappable); ok {
			at := fyne.NewPos(obj.Size().Width/2, obj.Size().Height/2)
			if text, ok := common.TextOf(obj); ok {
				at = text.Middle()
			}
			t.Tapped(&fyne.PointEvent{Position: at, AbsolutePosition: n.Origin.Add(at)})
		}
		w.mirrorActing = false
		handleKeyboard(w.view(), w.canvas.Focused())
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
		view.SetMirror(nil)
	}
}
