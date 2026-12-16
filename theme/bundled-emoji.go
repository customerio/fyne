//go:build !no_emoji && !wasm && !test_web_driver

package theme

import (
	_ "embed"

	"fyne.io/fyne/v2"
)

//go:embed font/EmojiOneColor.otf
var emojiFontData []byte

var bundledEmoji fyne.Resource = &fyne.StaticResource{
	StaticName:    "EmojiOneColor.otf",
	StaticContent: emojiFontData,
}
