package theme

import (
	"fyne.io/fyne/v2"
)

type renderingTheme struct {
	th    fyne.Theme
	scope string
}

var themeStack []renderingTheme

// CurrentlyRenderingWithFallback returns the theme that is currently being used during rendering or layout
// calculations. If there is no override in effect then the fallback is returned.
func CurrentlyRenderingWithFallback(f fyne.Theme) fyne.Theme {
	if len(themeStack) == 0 {
		return f
	}

	return themeStack[len(themeStack)-1].th
}

// CurrentlyRenderingScope returns the cache scope of the theme that is currently being used during rendering or
// layout calculations, or "" if there is no override in effect.
func CurrentlyRenderingScope() string {
	if len(themeStack) == 0 {
		return ""
	}

	return themeStack[len(themeStack)-1].scope
}

// PushRenderingTheme is used by the ThemeOverride container to stack the current theme, and the cache scope
// made for it, during rendering and calculations.
func PushRenderingTheme(th fyne.Theme, scope string) {
	themeStack = append(themeStack, renderingTheme{th: th, scope: scope})
}

// PopRenderingTheme is used by the ThemeOverride container to remove an overridden theme during rendering
// and calculations.
func PopRenderingTheme() {
	themeStack[len(themeStack)-1] = renderingTheme{}
	themeStack = themeStack[:len(themeStack)-1]
}
