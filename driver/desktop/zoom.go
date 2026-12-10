package desktop

// Zoomer is a window whose content can be drawn larger or smaller without
// the window changing size.
type Zoomer interface {
	Zoom() float32
	SetZoom(zoom float32)
}
