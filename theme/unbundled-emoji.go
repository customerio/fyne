//go:build no_emoji || wasm || test_web_driver

package theme

import "fyne.io/fyne/v2"

// bundledEmoji is nil on the web, so its download is smaller, and an app passes the font to SetDefaultEmojiFont once it has fetched it.
var bundledEmoji fyne.Resource
