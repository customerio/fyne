package painter

import (
	"bytes"
	"image"
	"image/draw"
	"math"
	"slices"

	"github.com/fyne-io/oksvg"
	"github.com/go-text/render"
	"github.com/go-text/typesetting/font"
	"github.com/go-text/typesetting/shaping"
	"github.com/srwiley/rasterx"

	"fyne.io/fyne/v2"
)

// drawShapedRun is r.DrawShapedRunAt, except that it draws SVG glyphs itself.
// go-text fits an SVG glyph's viewBox into the glyph's ink box, but the viewBox
// maps to the em square, so its emoji come out small and high on the line.
func drawShapedRun(r *render.Renderer, run shaping.Output, dst draw.Image, x, y int) {
	isSVG := func(g shaping.Glyph) bool { return isSVGGlyph(run.Face, g.GlyphID) }
	if !slices.ContainsFunc(run.Glyphs, isSVG) {
		r.DrawShapedRunAt(run, dst, x, y)
		return
	}

	pen := float32(x)
	for _, g := range run.Glyphs {
		if svg, ok := run.Face.GlyphData(g.GlyphID).(font.GlyphSVG); ok {
			err := drawSVGGlyph(dst, svg.Source, r.FontSize*r.PixScale, float32(run.Face.Upem()),
				pen+fixed266ToFloat32(g.XOffset)*r.PixScale, float32(y)-fixed266ToFloat32(g.YOffset)*r.PixScale)
			if err != nil {
				fyne.LogError("SVG glyph draw error", err)
			}
		} else {
			one := shaping.Output{Face: run.Face, Glyphs: []shaping.Glyph{g}}
			r.DrawShapedRunAt(one, dst, int(pen), y)
		}
		pen += fixed266ToFloat32(g.Advance) * r.PixScale
	}
}

func isSVGGlyph(face *font.Face, id font.GID) bool {
	_, ok := face.GlyphData(id).(font.GlyphSVG)
	return ok
}

// drawSVGGlyph draws an OpenType SVG glyph of an em pixels tall, its pen at x
// on the baseline. The document's coordinates run down from there in font
// units, unless a viewBox maps its own onto the em square.
func drawSVGGlyph(dst draw.Image, source []byte, em, upem, x, baseline float32) error {
	icon, err := oksvg.ReadIconStream(bytes.NewReader(source))
	if err != nil {
		return err
	}

	box := icon.ViewBox
	if box.W <= 0 || box.H <= 0 {
		box.X, box.Y, box.W, box.H = 0, 0, float64(upem), float64(upem)
	}
	scale := float64(em) / box.W

	// The viewBox's top left is the glyph's origin, on the baseline, so ink
	// is mostly above it. The image has half an em of room around the em
	// square the glyph stands in.
	margin := math.Ceil(float64(em) / 2)
	size := int(math.Ceil(float64(em)+2*margin)) + 1
	img := image.NewRGBA(image.Rect(0, 0, size, size))

	// Whole pixels place the image; the pen's fraction is drawn into it.
	wholeX, wholeY := math.Floor(float64(x)), math.Floor(float64(baseline))
	originX, originY := margin, margin+math.Ceil(float64(em))
	icon.Transform = rasterx.Identity.
		Translate(originX+float64(x)-wholeX, originY+float64(baseline)-wholeY).
		Scale(scale, scale).
		Translate(-box.X, -box.Y)
	scanner := rasterx.NewScannerGV(size, size, img, img.Bounds())
	icon.Draw(rasterx.NewDasher(size, size, scanner), 1)

	at := image.Pt(int(wholeX-originX), int(wholeY-originY))
	draw.Draw(dst, img.Bounds().Add(at), img, image.Point{}, draw.Over)
	return nil
}
