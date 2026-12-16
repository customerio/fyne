// Package browser is the browser backend of github.com/fyne-io/glfw-js, a
// glfw-like API over an HTML5 canvas that Fyne's web driver uses to create
// its GL context and receive input events.
package browser

// ContextWatcher is a general mechanism for being notified when context is made current or detached.
type ContextWatcher interface {
	// OnMakeCurrent is called after a context is made current.
	// context is is a platform-specific representation of the context, or nil if unavailable.
	OnMakeCurrent(context any)

	// OnDetach is called after the current context is detached.
	OnDetach()
}

// VidMode describes a single video mode.
type VidMode struct {
	Width       int // The width, in pixels, of the video mode.
	Height      int // The height, in pixels, of the video mode.
	RedBits     int // The bit depth of the red channel of the video mode.
	GreenBits   int // The bit depth of the green channel of the video mode.
	BlueBits    int // The bit depth of the blue channel of the video mode.
	RefreshRate int // The refresh rate, in Hz, of the video mode.
}
