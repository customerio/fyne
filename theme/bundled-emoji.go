//go:build !no_emoji && !js

package theme

import (
	_ "embed"

	"fyne.io/fyne/v2"
)

//go:embed font/EmojiOneColor.otf
var emojiFontData []byte

var emoji fyne.Resource = &fyne.StaticResource{
	StaticName:    "EmojiOneColor.otf",
	StaticContent: emojiFontData,
}
