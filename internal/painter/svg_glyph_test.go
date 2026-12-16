package painter_test

import (
	"image"
	"image/color"
	"os"
	"testing"

	"github.com/stretchr/testify/assert"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/internal/painter"
	"fyne.io/fyne/v2/test"
	"fyne.io/fyne/v2/theme"
)

// inkBounds is the smallest rectangle holding every pixel drawn.
func inkBounds(img *image.NRGBA) image.Rectangle {
	out := image.Rectangle{}
	for y := img.Rect.Min.Y; y < img.Rect.Max.Y; y++ {
		for x := img.Rect.Min.X; x < img.Rect.Max.X; x++ {
			if img.NRGBAAt(x, y).A > 0x40 {
				out = out.Union(image.Rect(x, y, x+1, y+1))
			}
		}
	}
	return out
}

// withEmojiFont sets the emoji font from the theme's source when the build has none, because a web build starts without it.
func withEmojiFont(t *testing.T) {
	if theme.DefaultEmojiFont() != nil {
		return
	}
	data, err := os.ReadFile("../../theme/font/EmojiOneColor.otf")
	if err != nil {
		t.Fatal(err)
	}
	theme.SetEmojiFont(&fyne.StaticResource{StaticName: "EmojiOneColor.otf", StaticContent: data})
	t.Cleanup(func() { theme.SetEmojiFont(nil) })
}

func TestDrawString_SVGEmojiFillsTheLine(t *testing.T) {
	test.NewTempApp(t)
	withEmojiFont(t)
	const size = 100
	style := fyne.TextStyle{}
	face := painter.CachedFontFace(style, nil, nil)

	for name, draw := range map[string]func(*image.NRGBA, string){
		"software": func(img *image.NRGBA, s string) {
			painter.DrawString(img, s, color.Black, face.Fonts, size, 1, style)
		},
		"native": func(img *image.NRGBA, s string) {
			painter.DrawStringNative(img, s, color.Black, face.Fonts, size, 1, style, 0)
		},
	} {
		t.Run(name, func(t *testing.T) {
			_, baseline := painter.RenderedTextSize("👍", size, style, nil)
			img := image.NewNRGBA(image.Rect(0, 0, 2*size, 2*size))
			draw(img, "👍")
			ink := inkBounds(img)

			// The thumb is nearly an em tall and stands just below the baseline.
			assert.Greater(t, ink.Dy(), size*8/10, "ink %v", ink)
			assert.InDelta(t, baseline+size*0.1, float32(ink.Max.Y), size*0.1, "ink %v, baseline %v", ink, baseline)
		})
	}
}

func TestDrawString_EmojiPresentationIsInColour(t *testing.T) {
	test.NewTempApp(t)
	withEmojiFont(t)
	for _, style := range []fyne.TextStyle{{}, {Monospace: true}} {
		face := painter.CachedFontFace(style, nil, nil)
		img := image.NewNRGBA(image.Rect(0, 0, 200, 200))
		painter.DrawString(img, "❤️", color.Black, face.Fonts, 100, 1, style)

		ink := inkBounds(img)
		middle := img.NRGBAAt(ink.Min.X+ink.Dx()/2, ink.Min.Y+ink.Dy()/2)
		assert.Greater(t, int(middle.R), int(middle.G)+80, "style %+v drew %v", style, middle)
	}
}
