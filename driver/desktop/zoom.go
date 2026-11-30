package desktop

type Zoomer interface {
	Zoom() float32
	SetZoom(zoom float32)
}
