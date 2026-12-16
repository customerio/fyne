package glfw

import "fyne.io/fyne/v2"

// dropFiles hands n files to dropped at pos and reports whether it did, and
// holds the files only then, so files nothing takes are never kept.
func dropFiles(n int, dropped func(fyne.Position, []fyne.URI), hold func() []fyne.URI, pos func() fyne.Position) bool {
	if n == 0 || dropped == nil {
		return false
	}
	dropped(pos(), hold())
	return true
}
