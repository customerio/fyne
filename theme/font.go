package theme

import (
	"bytes"
	"image/color"
	"sync/atomic"

	gofont "github.com/go-text/typesetting/font"

	"fyne.io/fyne/v2"
)

// emojiFont holds the emoji font in emoji, because an atomic.Value needs one concrete type.
type emojiFont struct {
	font fyne.Resource
}

// emoji holds the font that SetDefaultEmojiFont set, so the painter can read it from any goroutine.
var emoji atomic.Value

// DefaultEmojiFont returns the font resource for the default emoji font.
// This returns nil if the application was built with -tags no_emoji, and on the web until SetDefaultEmojiFont is called.
//
// Since: 2.4
func DefaultEmojiFont() fyne.Resource {
	if held, ok := emoji.Load().(emojiFont); ok {
		return held.font
	}
	return bundledEmoji
}

// SetDefaultEmojiFont sets the font that DefaultEmojiFont returns and draws every window's text again with it.
// A web app starts with no emoji font, so that its download is smaller, and can pass one here once it has fetched it.
// Passing nil removes the emoji font; a font that is empty or does not parse is logged and the current one is kept.
//
// Since: 2.9
func SetDefaultEmojiFont(font fyne.Resource) {
	if font != nil {
		if _, err := gofont.ParseTTF(bytes.NewReader(font.Content())); err != nil {
			fyne.LogError("emoji font "+font.Name()+" was not set", err)
			return
		}
	}
	emoji.Store(emojiFont{font: font})

	app := fyne.CurrentApp()
	if app == nil {
		return
	}
	// The settings clear the font caches and refresh each window when they apply again, so the new font is drawn.
	if s, ok := app.Settings().(interface{ RefreshFonts() }); ok {
		s.RefreshFonts()
	}
}

// DefaultTextBoldFont returns the font resource for the built-in bold font style.
// This is the monospace font if the application was built with -tags no_default_text_fonts.
func DefaultTextBoldFont() fyne.Resource {
	return bold
}

// DefaultTextBoldItalicFont returns the font resource for the built-in bold and italic font style.
// This is the monospace font if the application was built with -tags no_default_text_fonts.
func DefaultTextBoldItalicFont() fyne.Resource {
	return bolditalic
}

// DefaultTextFont returns the font resource for the built-in regular font style.
// This is the monospace font if the application was built with -tags no_default_text_fonts.
func DefaultTextFont() fyne.Resource {
	return regular
}

// DefaultTextItalicFont returns the font resource for the built-in italic font style.
// This is the monospace font if the application was built with -tags no_default_text_fonts.
func DefaultTextItalicFont() fyne.Resource {
	return italic
}

// DefaultTextMonospaceFont returns the font resource for the built-in monospace font face.
func DefaultTextMonospaceFont() fyne.Resource {
	return monospace
}

// DefaultSymbolFont returns the font resource for the built-in symbol font.
//
// Since: 2.2
func DefaultSymbolFont() fyne.Resource {
	return symbol
}

// Font looks up the font for current theme and text style.
//
// Since: 2.5
func Font(style fyne.TextStyle) fyne.Resource {
	return safeFontLookup(style)
}

// TextBoldFont returns the font resource for the bold font style.
func TextBoldFont() fyne.Resource {
	return safeFontLookup(fyne.TextStyle{Bold: true})
}

// TextBoldItalicFont returns the font resource for the bold and italic font style.
func TextBoldItalicFont() fyne.Resource {
	return safeFontLookup(fyne.TextStyle{Bold: true, Italic: true})
}

// TextColor returns the theme's standard text color - this is actually the foreground color since 1.4.
//
// Deprecated: Use theme.ForegroundColor() colour instead.
func TextColor() color.Color {
	return safeColorLookup(ColorNameForeground, currentVariant())
}

// TextFont returns the font resource for the regular font style.
func TextFont() fyne.Resource {
	return safeFontLookup(fyne.TextStyle{})
}

// TextItalicFont returns the font resource for the italic font style.
func TextItalicFont() fyne.Resource {
	return safeFontLookup(fyne.TextStyle{Italic: true})
}

// TextMonospaceFont returns the font resource for the monospace font face.
func TextMonospaceFont() fyne.Resource {
	return safeFontLookup(fyne.TextStyle{Monospace: true})
}

// SymbolFont returns the font resource for the symbol font style.
//
// Since: 2.4
func SymbolFont() fyne.Resource {
	return safeFontLookup(fyne.TextStyle{Symbol: true})
}

func safeFontLookup(s fyne.TextStyle) fyne.Resource {
	font := Current().Font(s)
	if font != nil {
		return font
	}
	fyne.LogError("Loaded theme returned nil font", nil)

	if s.Monospace {
		return DefaultTextMonospaceFont()
	}
	if s.Bold {
		if s.Italic {
			return DefaultTextBoldItalicFont()
		}
		return DefaultTextBoldFont()
	}
	if s.Italic {
		return DefaultTextItalicFont()
	}
	if s.Symbol {
		return DefaultSymbolFont()
	}

	return DefaultTextFont()
}
