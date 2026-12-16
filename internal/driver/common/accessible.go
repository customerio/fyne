package common

import (
	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/internal/cache"
)

// AccessibleText is the first line of text an accessible object draws.
type AccessibleText struct {
	Text *canvas.Text
	// Position is the line's, relative to the accessible object.
	Position fyne.Position
	// LineHeight is the distance to the second line, or the line's height
	// when there is only one.
	LineHeight float32
}

// TextOf finds the first visible, non-empty line of text drawn inside obj.
func TextOf(obj fyne.CanvasObject) (AccessibleText, bool) {
	var f textFinder
	f.visit(obj, fyne.Position{}.Subtract(obj.Position()))
	switch {
	case f.found.Text == nil:
		return AccessibleText{}, false
	case f.second:
		f.found.LineHeight = f.secondY - f.found.Position.Y
	default:
		f.found.LineHeight = f.found.Text.Size().Height
	}
	return f.found, true
}

type textFinder struct {
	found   AccessibleText
	second  bool
	secondY float32
}

// visit reports true once it has the first line and the start of the second.
func (f *textFinder) visit(o fyne.CanvasObject, offset fyne.Position) bool {
	if o == nil || !o.Visible() {
		return false
	}
	pos := offset.Add(o.Position())
	var children []fyne.CanvasObject
	switch co := o.(type) {
	case *canvas.Text:
		if co.Text == "" {
			return false
		}
		if f.found.Text == nil {
			f.found = AccessibleText{Text: co, Position: pos}
			return false
		}
		if pos.Y >= f.found.Position.Y+f.found.Text.Size().Height/2 {
			f.second, f.secondY = true, pos.Y
			return true
		}
		return false
	case *fyne.Container:
		children = co.Objects
	case fyne.Widget:
		children = cache.Renderer(co).Objects()
	}
	for _, child := range children {
		if f.visit(child, pos) {
			return true
		}
	}
	return false
}

// Middle is the middle of the drawn line, relative to the accessible object.
func (t AccessibleText) Middle() fyne.Position {
	box := t.Text.Size()
	width := min(box.Width, fyne.MeasureText(t.Text.Text, t.Text.TextSize, t.Text.TextStyle).Width)
	x := width / 2
	switch t.Text.Alignment {
	case fyne.TextAlignCenter:
		x = box.Width / 2
	case fyne.TextAlignTrailing:
		x = box.Width - width/2
	}
	return t.Position.Add(fyne.NewPos(x, box.Height/2))
}
