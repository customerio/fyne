//go:build wasm || test_web_driver

package glfw

import (
	"context"
	_ "image/png" // for the icon
	"sync"
	"syscall/js"
	"time"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/driver/desktop"
	"fyne.io/fyne/v2/internal"
	"fyne.io/fyne/v2/internal/cache"
	"fyne.io/fyne/v2/internal/driver/glfw/browser"
	"fyne.io/fyne/v2/internal/painter/gl"
	intRepo "fyne.io/fyne/v2/internal/repository"
	"fyne.io/fyne/v2/internal/scale"
)

type Cursor struct {
	JSName string
}

type monitor = browser.Monitor

const defaultTitle = "Fyne Application"

// Input modes.
const (
	CursorMode             browser.InputMode = browser.CursorMode
	StickyKeysMode         browser.InputMode = browser.StickyKeysMode
	StickyMouseButtonsMode browser.InputMode = browser.StickyMouseButtonsMode
	LockKeyMods            browser.InputMode = browser.LockKeyMods
	RawMouseMotion         browser.InputMode = browser.RawMouseMotion
)

// Cursor mode values.
const (
	CursorNormal   int = browser.CursorNormal
	CursorHidden   int = browser.CursorHidden
	CursorDisabled int = browser.CursorDisabled
)

// Declare conformity to Window interface
var _ fyne.Window = (*window)(nil)

type window struct {
	viewport  *browser.Window
	frame     presentGate
	created   bool
	decorate  bool
	closing   bool
	fixedSize bool

	cursor   desktop.Cursor
	canvas   *glCanvas
	driver   *gLDriver
	title    string
	icon     fyne.Resource
	mainmenu *fyne.MainMenu

	announcedFocus fyne.Focusable
	focusName      string
	focusSpeech    string
	mirrored       []browser.MirrorNode
	mirrorHandled  bool
	mirrorActing   bool

	master                          bool
	fullScreen, fullScreenSecondary bool
	centered, visible               bool
	mousePosUpdateProcessed         bool
	newMousePosX, newMousePosY      float64
	mousePos                        fyne.Position
	mouseDragged                    fyne.Draggable
	mouseDraggedObjStart            fyne.Position
	mouseDraggedOffset              fyne.Position
	mouseDragPos                    fyne.Position
	mouseDragStarted                bool
	mouseButton                     desktop.MouseButton
	mouseOver                       desktop.Hoverable
	mouseLastClick                  fyne.CanvasObject
	mousePressed                    fyne.CanvasObject
	mouseOpenedOverlay              desktop.MouseButton // held buttons whose press opened a new top overlay
	mouseClickCount                 int
	mouseCancelFunc                 context.CancelFunc

	// cursorPosition, when set, reports where the cursor is, for tests.
	cursorPosition func() (xpos, ypos float64, ok bool)
	// pointerInjected is set while the pointer is where InjectMouseMove put
	// it, which the OS cursor does not follow.
	pointerInjected bool

	onClosed           func()
	onCloseIntercepted func()
	onDropped          func(pos fyne.Position, items []fyne.URI)

	menuTogglePending       fyne.KeyName
	menuDeactivationPending fyne.KeyName

	xpos, ypos                      int
	width, height                   int
	requestedWidth, requestedHeight int
	shouldWidth, shouldHeight       int
	shouldExpand                    bool

	pending []func()

	lastWalkedTime   time.Time
	sizeLimitWarning sync.Once
}

func (w *window) SetFullScreen(full bool) {
	w.fullScreen = true
}

// centerOnScreen handles the logic for centering a window
func (w *window) CenterOnScreen() {
	// FIXME: not supported with WebGL
	w.centered = true
}

func (w *window) SetOnDropped(dropped func(pos fyne.Position, items []fyne.URI)) {
	w.onDropped = dropped
}

// filesDropped gives the files as URIs that storage reads, because a browser
// shows a page no paths.
func (w *window) filesDropped(_ *browser.Window, files js.Value) {
	runOnMain(func() {
		dropFiles(files.Length(), w.onDropped, holdDropped(files), func() fyne.Position {
			w.ensurePositionProcessed()
			return w.mousePos
		})
	})
}

// holdDropped returns a func that records each file of a JavaScript array only
// when called, so files nothing takes are never held.
func holdDropped(files js.Value) func() []fyne.URI {
	return func() []fyne.URI {
		uris := make([]fyne.URI, files.Length())
		for i := range uris {
			uris[i] = intRepo.BrowserFiles().AddDropped(files.Index(i))
		}
		return uris
	}
}

// cursorEntered takes the hover off whatever the pointer left unless a drag
// is running, because no mouse move follows the pointer out of the page.
func (w *window) cursorEntered(_ *browser.Window, entered bool) {
	if entered {
		return
	}
	runOnMain(func() {
		if w.mouseButton != 0 || w.mouseDragged != nil {
			return
		}
		w.mousePosUpdateProcessed = true
		w.mouseOut()
	})
}

// pastedFilesPosition puts pasted files on the focused object, because a
// paste goes to what has focus, or on the pointer when nothing has focus.
func (w *window) pastedFilesPosition() fyne.Position {
	obj, ok := w.canvas.Focused().(fyne.CanvasObject)
	if !ok {
		w.ensurePositionProcessed()
		return w.mousePos
	}
	pos := w.driver.AbsolutePositionForObject(obj)
	size := obj.Size()
	return fyne.NewPos(pos.X+size.Width/2, pos.Y+size.Height/2)
}

// placeTextInputCaret puts the browser's input textarea on the focused
// widget's text caret, so an IME opens its candidate window there.
func (w *window) placeTextInputCaret() {
	view := w.view()
	if view == nil {
		return
	}
	pos, size, ok := caretOf(w.canvas.Focused(), w.driver.AbsolutePositionForObject)
	if !ok {
		return
	}
	view.SetTextInputCaret(
		float64(scale.ToScreenCoordinate(w.canvas, pos.X)),
		float64(scale.ToScreenCoordinate(w.canvas, pos.Y)),
		float64(scale.ToScreenCoordinate(w.canvas, size.Height)),
	)
}

// placeTextInputCaretAfterPaint runs before the frame wait, so a composition
// starting during the wait opens at the caret just painted, and leaves an open
// composition alone, because WebKit may commit or cancel it when it moves.
func (w *window) placeTextInputCaretAfterPaint() {
	if view := w.view(); view == nil || view.Composing() {
		return
	}
	w.placeTextInputCaret()
}

// compositionStarted re-places the textarea because an IME's keydown is left
// to the browser, so no key handler moved it after the caret last moved.
func (w *window) compositionStarted(_ *browser.Window) {
	runOnMain(w.placeTextInputCaret)
}

func (w *window) doCenterOnScreen() {
	// FIXME: no meaning for defining center on screen in WebGL
}

func (w *window) RequestFocus() {
	// FIXME: no meaning for defining focus in WebGL
}

func (w *window) SetIcon(icon fyne.Resource) {
	// FIXME: no support for SetIcon yet
}

func (w *window) SetMaster() {
	// FIXME: there could really only be one window
}

func (w *window) fitContent() {
	w.shouldWidth, w.shouldHeight = w.requestedWidth, w.requestedHeight
}

func (w *window) getMonitorForWindow() *monitor {
	return browser.GetPrimaryMonitor()
}

func (w *window) getSecondaryMonitor() *monitor {
	return browser.GetPrimaryMonitor()
}

func scaleForDpi(xdpi int) float32 {
	switch {
	case xdpi > 1000:
		// assume that this is a mistake and bail
		return float32(1.0)
	case xdpi > 192:
		return float32(1.5)
	case xdpi > 144:
		return float32(1.35)
	case xdpi > 120:
		return float32(1.2)
	default:
		return float32(1.0)
	}
}

func (w *window) detectScale() float32 {
	return scaleForDpi(int(96))
}

func (w *window) moved(_ *browser.Window, x, y int) {
	runOnMain(func() {
		w.processMoved(x, y)
	})
}

func (w *window) resized(_ *browser.Window, width, height int) {
	runOnMain(func() {
		w.canvas.scale = w.calculatedScale()
		w.processResized(width, height)
		w.placeTextInputCaret()
	})
}

func (w *window) frameSized(_ *browser.Window, width, height int) {
	runOnMain(func() {
		w.processFrameSized(width, height)
	})
}

func (w *window) refresh(_ *browser.Window) {
	runOnMain(w.processRefresh)
}

func (w *window) closed(viewport *browser.Window) {
	runOnMain(func() {
		viewport.SetShouldClose(false) // reset the closed flag until we check the veto in processClosed

		w.processClosed()
	})
}

func fyneToNativeCursor(cursor desktop.Cursor) (*Cursor, bool) {
	if _, ok := cursor.(desktop.StandardCursor); !ok {
		return nil, false // Custom cursors not implemented yet.
	}

	name := "default"
	switch cursor {
	case desktop.TextCursor:
		name = "text"
	case desktop.CrosshairCursor:
		name = "crosshair"
	case desktop.DefaultCursor:
		name = "default"
	case desktop.PointerCursor:
		name = "pointer"
	case desktop.HResizeCursor:
		name = "ew-resize"
	case desktop.VResizeCursor:
		name = "ns-resize"
	case desktop.NESWResizeCursor:
		name = "nesw-resize"
	case desktop.NWSEResizeCursor:
		name = "nwse-resize"
	case desktop.HiddenCursor:
		name = "none"
	}

	return &Cursor{JSName: name}, false
}

func (w *window) SetCursor(cursor *Cursor) {
	setCursor(cursor.JSName)
}

func (w *window) setCustomCursor(rawCursor *Cursor, isCustomCursor bool) {
}

func (w *window) mouseMoved(_ *browser.Window, xpos, ypos float64) {
	w.pointerInjected = false
	w.newMousePosX = w.scaleInput(xpos)
	w.newMousePosY = w.scaleInput(ypos)
	w.mousePosUpdateProcessed = false
}

func (w *window) mouseClicked(viewport *browser.Window, btn browser.MouseButton, action browser.Action, mods browser.ModifierKey) {
	runOnMain(func() {
		button, modifiers := convertMouseButton(btn, mods)
		mouseAction := convertAction(action)

		w.processMouseClicked(button, mouseAction, modifiers)
		if mouseAction == release {
			// The click may have moved or replaced what is under a pointer
			// that has not moved, so the next frame finds what it hovers.
			w.mousePosUpdateProcessed = false
		}
		w.placeTextInputCaret()
	})
}

func (w *window) mouseScrolled(viewport *browser.Window, xoff, yoff float64) {
	runOnMain(func() {
		if xoff == 0 &&
			(viewport.GetKey(browser.KeyLeftShift) == browser.Press ||
				viewport.GetKey(browser.KeyRightShift) == browser.Press) {
			xoff, yoff = yoff, xoff
		}

		w.processMouseScrolled(xoff, yoff)
		w.placeTextInputCaret()
	})
}

func convertMouseButton(btn browser.MouseButton, mods browser.ModifierKey) (desktop.MouseButton, fyne.KeyModifier) {
	modifier := desktopModifier(mods)
	rightClick := false
	if isMacOSRuntime() {
		if modifier&fyne.KeyModifierControl != 0 {
			rightClick = true
			modifier &^= fyne.KeyModifierControl
		}
		if modifier&fyne.KeyModifierSuper != 0 {
			modifier |= fyne.KeyModifierControl
			modifier &^= fyne.KeyModifierSuper
		}
	}

	switch btn {
	case browser.MouseButton1:
		if rightClick {
			return desktop.MouseButtonSecondary, modifier
		}
		return desktop.MouseButtonPrimary, modifier
	case browser.MouseButton2:
		return desktop.MouseButtonSecondary, modifier
	case browser.MouseButton3:
		return desktop.MouseButtonTertiary, modifier
	default:
		return 0, modifier
	}
}

//gocyclo:ignore
func glfwKeyToKeyName(key browser.Key) fyne.KeyName {
	switch key {
	// numbers - lookup by code to avoid AZERTY using the symbol name instead of number
	case browser.Key0, browser.KeyKP0:
		return fyne.Key0
	case browser.Key1, browser.KeyKP1:
		return fyne.Key1
	case browser.Key2, browser.KeyKP2:
		return fyne.Key2
	case browser.Key3, browser.KeyKP3:
		return fyne.Key3
	case browser.Key4, browser.KeyKP4:
		return fyne.Key4
	case browser.Key5, browser.KeyKP5:
		return fyne.Key5
	case browser.Key6, browser.KeyKP6:
		return fyne.Key6
	case browser.Key7, browser.KeyKP7:
		return fyne.Key7
	case browser.Key8, browser.KeyKP8:
		return fyne.Key8
	case browser.Key9, browser.KeyKP9:
		return fyne.Key9

	// non-printable
	case browser.KeyEscape:
		return fyne.KeyEscape
	case browser.KeyEnter:
		return fyne.KeyReturn
	case browser.KeyTab:
		return fyne.KeyTab
	case browser.KeyBackspace:
		return fyne.KeyBackspace
	case browser.KeyInsert:
		return fyne.KeyInsert
	case browser.KeyDelete:
		return fyne.KeyDelete
	case browser.KeyRight:
		return fyne.KeyRight
	case browser.KeyLeft:
		return fyne.KeyLeft
	case browser.KeyDown:
		return fyne.KeyDown
	case browser.KeyUp:
		return fyne.KeyUp
	case browser.KeyPageUp:
		return fyne.KeyPageUp
	case browser.KeyPageDown:
		return fyne.KeyPageDown
	case browser.KeyHome:
		return fyne.KeyHome
	case browser.KeyEnd:
		return fyne.KeyEnd

	case browser.KeySpace:
		return fyne.KeySpace
	case browser.KeyKPEnter:
		return fyne.KeyEnter

	// desktop
	case browser.KeyLeftShift:
		return desktop.KeyShiftLeft
	case browser.KeyRightShift:
		return desktop.KeyShiftRight
	case browser.KeyLeftControl:
		return desktop.KeyControlLeft
	case browser.KeyRightControl:
		return desktop.KeyControlRight
	case browser.KeyLeftAlt:
		return desktop.KeyAltLeft
	case browser.KeyRightAlt:
		return desktop.KeyAltRight
	case browser.KeyLeftSuper:
		return desktop.KeySuperLeft
	case browser.KeyRightSuper:
		return desktop.KeySuperRight
	case browser.KeyMenu:
		return desktop.KeyMenu
	case browser.KeyPrintScreen:
		return desktop.KeyPrintScreen
	case browser.KeyCapsLock:
		return desktop.KeyCapsLock

	// functions
	case browser.KeyF1:
		return fyne.KeyF1
	case browser.KeyF2:
		return fyne.KeyF2
	case browser.KeyF3:
		return fyne.KeyF3
	case browser.KeyF4:
		return fyne.KeyF4
	case browser.KeyF5:
		return fyne.KeyF5
	case browser.KeyF6:
		return fyne.KeyF6
	case browser.KeyF7:
		return fyne.KeyF7
	case browser.KeyF8:
		return fyne.KeyF8
	case browser.KeyF9:
		return fyne.KeyF9
	case browser.KeyF10:
		return fyne.KeyF10
	case browser.KeyF11:
		return fyne.KeyF11
	case browser.KeyF12:
		return fyne.KeyF12
	}

	return fyne.KeyUnknown
}

func keyCodeToKeyName(code string) fyne.KeyName {
	if len(code) != 1 {
		return fyne.KeyUnknown
	}

	char := code[0]
	if char >= 'a' && char <= 'z' {
		// Our alphabetical keys are all upper case characters.
		return fyne.KeyName('A' + char - 'a')
	}

	switch char {
	case '[':
		return fyne.KeyLeftBracket
	case '\\':
		return fyne.KeyBackslash
	case ']':
		return fyne.KeyRightBracket
	case '\'':
		return fyne.KeyApostrophe
	case ',':
		return fyne.KeyComma
	case '-':
		return fyne.KeyMinus
	case '.':
		return fyne.KeyPeriod
	case '/':
		return fyne.KeySlash
	case '*':
		return fyne.KeyAsterisk
	case '`':
		return fyne.KeyBackTick
	case ';':
		return fyne.KeySemicolon
	case '+':
		return fyne.KeyPlus
	case '=':
		return fyne.KeyEqual
	}

	return fyne.KeyUnknown
}

// keyToName names a punctuation key by the character its keyCode prints
// unshifted, through the desktop's keyCodeToKeyName, so ⌘⇧[ names
// KeyLeftBracket as glfw's unshifted key name does there.
func keyToName(code browser.Key) fyne.KeyName {
	if ret := glfwKeyToKeyName(code); ret != fyne.KeyUnknown {
		return ret
	}
	if ret := convertASCII(code); ret != fyne.KeyUnknown {
		return ret
	}
	return keyCodeToKeyName(punctuation(code))
}

// punctuation returns the character a punctuation key's keyCode prints on a
// US layout without Shift, because a keyCode stays the same with Shift held.
func punctuation(key browser.Key) string {
	switch key {
	case browser.KeyApostrophe:
		return "'"
	case browser.KeyComma:
		return ","
	case browser.KeyMinus:
		return "-"
	case browser.KeyPeriod:
		return "."
	case browser.KeySlash:
		return "/"
	case browser.KeySemicolon:
		return ";"
	case browser.KeyEqual:
		return "="
	case browser.KeyLeftBracket:
		return "["
	case browser.KeyBackslash:
		return "\\"
	case browser.KeyRightBracket:
		return "]"
	case browser.KeyGraveAccent:
		return "`"
	}
	return ""
}

func convertAction(action browser.Action) action {
	switch action {
	case browser.Press:
		return press
	case browser.Release:
		return release
	case browser.Repeat:
		return repeat
	}
	panic("Could not convert browser.Action.")
}

func convertASCII(key browser.Key) fyne.KeyName {
	if key < browser.KeyA || key > browser.KeyZ {
		return fyne.KeyUnknown
	}

	return fyne.KeyName(rune(key))
}

// keyPressed handles a key and the text it types in one main-loop call, so
// nothing runs between them and a menu shortcut can swallow the text.
func (w *window) keyPressed(viewport *browser.Window, key browser.Key, scancode int, action browser.Action, mods browser.ModifierKey, text string) {
	keyName := keyToName(key)
	keyDesktopModifier := desktopModifier(mods)
	keyAction := convertAction(action)
	keyASCII := convertASCII(key)

	runOnMain(func() {
		defer w.placeTextInputCaret()
		if w.processKeyPressed(keyName, keyASCII, scancode, keyAction, keyDesktopModifier) {
			return
		}
		for _, r := range text {
			w.processCharInput(r)
		}
	})
}

// pasted delivers a paste of files as a drop when the window takes drops and
// otherwise as a text paste, because Fyne's clipboard holds only text.
func (w *window) pasted(_ *browser.Window, p browser.Paste) {
	files := p.Files()
	runOnMain(func() {
		if dropFiles(files.Length(), w.onDropped, holdDropped(files), w.pastedFilesPosition) {
			return
		}
		w.dispatchShortcut(&fyne.ShortcutPaste{Clipboard: pasteClipboard{paste: p}})
		w.placeTextInputCaret()
	})
}

func desktopModifier(mods browser.ModifierKey) fyne.KeyModifier {
	var m fyne.KeyModifier
	if (mods & browser.ModShift) != 0 {
		m |= fyne.KeyModifierShift
	}
	if (mods & browser.ModControl) != 0 {
		m |= fyne.KeyModifierControl
	}
	if (mods & browser.ModAlt) != 0 {
		m |= fyne.KeyModifierAlt
	}
	if (mods & browser.ModSuper) != 0 {
		m |= fyne.KeyModifierSuper
	}
	return m
}

// charInput defines the character with modifiers callback which is called when a
// Unicode character is input regardless of what modifier keys are used.
//
// Characters do not map 1:1 to physical keys, as a key may produce zero, one or more characters.
func (w *window) charInput(viewport *browser.Window, char rune) {
	runOnMain(func() {
		w.processCharInput(char)
		w.placeTextInputCaret()
	})
}

func (w *window) focused(_ *browser.Window, focused bool) {
	// We must not wait on this one, the browser event can happen whilst we are processing other main thread items.
	runOnMainWithWait(func() {
		w.processFocused(focused)
	}, false)
}

func (w *window) DetachCurrentContext() {
	browser.DetachCurrentContext()
}

func (w *window) RescaleContext() {
	if w.viewport == nil {
		return
	}

	w.width, w.height = w.viewport.GetSize()
	scaledFull := fyne.NewSize(
		scale.ToFyneCoordinate(w.canvas, w.width),
		scale.ToFyneCoordinate(w.canvas, w.height),
	)
	w.canvas.Resize(scaledFull)

	// Ensure textures re-rasterize at the new scale
	w.RunWithContext(func() {
		cache.DeleteTextTexturesFor(w.canvas)
	})
	w.canvas.content.Refresh()
}

func (w *window) create() {
	// we can't hide the window in webgl, so there might be some artifact
	initWindowHints()

	pixWidth, pixHeight := w.screenSize(w.canvas.size)
	pixWidth = int(max(float32(pixWidth), float32(w.width)))
	if pixWidth == 0 {
		pixWidth = 10
	}
	pixHeight = int(max(float32(pixHeight), float32(w.height)))
	if pixHeight == 0 {
		pixHeight = 10
	}

	win, err := browser.CreateWindow(pixWidth, pixHeight, w.title, nil, nil)
	if err != nil {
		w.driver.initFailed("window creation error", err)
		return
	}

	w.viewport = win
	readWindow = w

	if w.view() == nil { // something went wrong above, it will have been logged
		return
	}

	// run the GL init on the draw thread
	w.RunWithContext(func() {
		w.canvas.SetPainter(gl.NewPainter(w.canvas, w))
		w.canvas.Painter().Init()
	})

	w.setDarkMode()

	win.SetCloseCallback(w.closed)
	win.SetPosCallback(w.moved)
	win.SetSizeCallback(w.resized)
	win.SetFramebufferSizeCallback(w.frameSized)
	win.SetRefreshCallback(w.refresh)
	win.SetCursorPosCallback(w.mouseMoved)
	win.SetMouseButtonCallback(w.mouseClicked)
	win.SetScrollCallback(w.mouseScrolled)
	win.SetKeyCallback(w.keyPressed)
	win.SetCharCallback(w.charInput)
	win.SetPasteCallback(w.pasted)
	win.SetCompositionStartCallback(w.compositionStarted)
	win.SetFocusCallback(w.focused)
	win.SetDropCallback(w.filesDropped)
	win.SetCursorEnterCallback(w.cursorEntered)

	onFocus := w.canvas.OnFocus
	w.canvas.OnFocus = func(obj fyne.Focusable) {
		if onFocus != nil {
			onFocus(obj)
		}
		w.placeTextInputCaret()
	}

	w.canvas.detectedScale = w.detectScale()
	w.canvas.scale = w.calculatedScale()
	w.canvas.texScale = w.detectTextureScale()
	// update window size now we have scaled detected
	w.fitContent()

	w.drainPendingEvents()

	w.requestedWidth, w.requestedHeight = w.width, w.height

	width, height := win.GetSize()
	w.processFrameSized(width, height)
	w.processResized(width, height)
}

// cursorPos reports no position unless a test sets one: in a browser every
// pointer event reaches the canvas, so the last one seen is where it is.
func (w *window) cursorPos() (xpos, ypos float64, ok bool) {
	if w.cursorPosition != nil {
		return w.cursorPosition()
	}
	return 0, 0, false
}

func (w *window) view() *browser.Window {
	if w.closing {
		return nil
	}
	return w.viewport
}

// wrapInner represents a window that is provided by an InnerWindow container in the canvas.
type wrapInner struct {
	fyne.Window
	inner *container.InnerWindow
	d     *gLDriver

	centered bool
	onClosed func()
}

func wrapInnerWindow(w *container.InnerWindow, root fyne.Window, d *gLDriver) fyne.Window {
	wrapped := &wrapInner{inner: w, d: d}
	wrapped.Window = root
	w.CloseIntercept = wrapped.doClose
	return wrapped
}

func (w *wrapInner) CenterOnScreen() {
	w.centered = true

	w.doCenter()
}

func (w *wrapInner) Close() {
	w.inner.Close()
}

func (w *wrapInner) Hide() {
	w.inner.Hide()
	w.updateVisibility()
}

func (w *wrapInner) Move(p fyne.Position) {
	w.inner.Move(p)
}

func (w *wrapInner) Resize(s fyne.Size) {
	w.inner.Resize(s)
}

func (w *wrapInner) SetContent(o fyne.CanvasObject) {
	w.inner.SetContent(o)
}

func (w *wrapInner) SetOnClosed(fn func()) {
	w.onClosed = fn
}

func (w *wrapInner) Show() {
	c := w.Window.Canvas().(*glCanvas)
	multi := c.webExtraWindows
	multi.Show()
	w.inner.Show()

	c.Overlays().Add(multi)

	if w.centered {
		w.doCenter()
	}
}

func (w *wrapInner) doCenter() {
	c := w.Window.Canvas().(*glCanvas)
	multi := c.webExtraWindows

	min := w.inner.MinSize()
	min = internal.MaxSizes(min, w.inner.Size())

	x := (multi.Size().Width - min.Width) / 2
	y := (multi.Size().Height - min.Height) / 2

	w.inner.Move(fyne.NewPos(x, y))
}

func (w *wrapInner) doClose() {
	c := w.Window.Canvas().(*glCanvas)
	multi := c.webExtraWindows

	pos := -1
	for i, child := range multi.Windows {
		if child == w.inner {
			pos = i
			w.inner.Hide()
			break
		}
	}
	if pos != -1 {
		count := len(multi.Windows)
		copy(multi.Windows[pos:], multi.Windows[pos+1:])
		multi.Windows[count-1] = nil
		multi.Windows = multi.Windows[:count-1]
	}

	if w.onClosed != nil {
		w.onClosed()
	}
	w.updateVisibility()
}

func (w *wrapInner) updateVisibility() {
	c := w.Window.Canvas().(*glCanvas)
	multi := c.webExtraWindows

	visible := 0
	for _, win := range multi.Windows {
		if win.Visible() {
			visible++
		}
	}

	if visible > 0 {
		multi.Refresh()
	} else {
		multi.Hide()
		c.Overlays().Remove(multi)
	}
}

func (w *window) scaleInput(in float64) float64 {
	return in
}

func (*window) zoomFactor() float32 {
	return 1
}
