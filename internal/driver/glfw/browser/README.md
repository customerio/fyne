# browser

The browser backend of [github.com/fyne-io/glfw-js](https://github.com/fyne-io/glfw-js)
v0.4.0 (MIT, see LICENSE), moved here so the web driver's fixes live with it.
Only the wasm files are kept; the desktop backend went, since the desktop
driver uses go-gl/glfw directly.

Changes from upstream:

- The package is `browser`, not `glfw`.
- `SwapBuffers` waits at most 100 ms for an animation frame and asks for one
  only when none is outstanding, and the frame callback never blocks, so a
  hidden tab no longer freezes the app.
- The window focus and blur callbacks run in a goroutine, like the other
  input callbacks.
- keydown types a key's text by rune, so é, 日 and 😀 arrive, and lets Option
  and AltGr type.
- Dead keys, IME keys and the paste chord keep their browser default. A hidden
  textarea (`textinput_wasm.go`) holds focus, and its `compositionend`,
  non-composing `insertText` and the document's `paste` event become typed
  text and a clipboard read.
- `GetClipboardString` answers from a paste event in the last 2 s, so pasting
  raises no permission prompt, and its callbacks never block.
- Before each key event, modifier presses and releases are sent wherever the
  event's modifier flags disagree with the keys seen (`keymods_wasm.go`); a
  modifier with no location counts as the left one; key events carry the DOM
  keyCode as their scancode.
