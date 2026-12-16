package driver

import (
	"math"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/internal/cache"
)

// AccessibleNode is a visible fyne.Accessible object, with its bounds in the
// canvas cut to the scrolled areas that hold it.
type AccessibleNode struct {
	Object   fyne.CanvasObject
	Role     fyne.AccessibleRole
	Label    string
	Position fyne.Position
	Size     fyne.Size
	// Origin is the object's position in the canvas before the cut.
	Origin fyne.Position
}

// WalkAccessible visits, in painting order, each visible accessible object in
// obj's tree that isn't a container or scrolled wholly out of view, and skips
// its children because its label names what it draws.
func WalkAccessible(obj fyne.CanvasObject, visit func(AccessibleNode)) {
	huge := float32(math.MaxInt32)
	visitAccessible(obj, fyne.Position{}, fyne.NewPos(-huge/2, -huge/2), fyne.NewSize(huge, huge), visit)
}

// WalkAccessibleLayers walks only the top overlay when there is one, because it
// takes all input, and otherwise each of roots, as FindObjectAtPositionMatching
// does.
func WalkAccessibleLayers(visit func(AccessibleNode), overlay fyne.CanvasObject, roots ...fyne.CanvasObject) {
	if overlay != nil {
		WalkAccessible(overlay, visit)
		return
	}
	for _, root := range roots {
		WalkAccessible(root, visit)
	}
}

func visitAccessible(obj fyne.CanvasObject, offset, clipPos fyne.Position, clipSize fyne.Size, visit func(AccessibleNode)) {
	if obj == nil || !obj.Visible() {
		return
	}
	pos := offset.Add(obj.Position())
	size := obj.Size()

	if a, ok := obj.(fyne.Accessible); ok {
		if role := a.AccessibilityRole(); role != fyne.AccessibleRoleContainer {
			if p, s, ok := intersect(pos, size, clipPos, clipSize); ok {
				visit(AccessibleNode{Object: obj, Role: role, Label: a.AccessibilityLabel(), Position: p, Size: s, Origin: pos})
			}
			return
		}
	}

	var children []fyne.CanvasObject
	var renderer fyne.WidgetRenderer
	switch co := obj.(type) {
	case *fyne.Container:
		children = co.Objects
	case fyne.Widget:
		renderer = cache.Renderer(co)
		children = renderer.Objects()
	}
	if len(children) == 0 {
		return
	}
	if isClipWithRenderer(obj, renderer) {
		var ok bool
		if clipPos, clipSize, ok = intersect(pos, size, clipPos, clipSize); !ok {
			return
		}
	}
	for _, child := range children {
		visitAccessible(child, pos, clipPos, clipSize, visit)
	}
}

func intersect(pos fyne.Position, size fyne.Size, clipPos fyne.Position, clipSize fyne.Size) (fyne.Position, fyne.Size, bool) {
	left := max(pos.X, clipPos.X)
	top := max(pos.Y, clipPos.Y)
	right := min(pos.X+size.Width, clipPos.X+clipSize.Width)
	bottom := min(pos.Y+size.Height, clipPos.Y+clipSize.Height)
	if right <= left || bottom <= top {
		return fyne.Position{}, fyne.Size{}, false
	}
	return fyne.NewPos(left, top), fyne.NewSize(right-left, bottom-top), true
}
