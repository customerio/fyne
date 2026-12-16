# webgl

The WebGL backend of [github.com/fyne-io/gl-js](https://github.com/fyne-io/gl-js)
v0.2.1-0.20260315212741-029c47fd27e8 (BSD, see LICENSE), moved here so the
web driver's fixes live with it. Only the WebGL files are kept; the OpenGL and
OpenGL ES backends went, since the other drivers use go-gl/gl and
internal/driver/mobile/gl directly.

Changes from upstream:

- The package is `webgl`, not `gl`.
- `TexSubImage2D` passes `int(format)`, because `js.ValueOf` rejects a raw
  `Enum` and every glyph upload panicked.
- `SliceToTypedArray` copies into one reused staging buffer instead of a new
  ArrayBuffer per call. Each new buffer stayed alive until Go's GC finalized
  its `js.Value`, and a 10 s terminal scroll pinned 1.2 GB of JS heap.
