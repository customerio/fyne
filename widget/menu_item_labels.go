package widget

import (
	"fyne.io/fyne/v2"
)

// shortcutLabelSet is how a platform writes a menu item's shortcut.
type shortcutLabelSet struct {
	alt, control, shift, super string
	modifierStyle, keyStyle    fyne.TextStyle
	keys                       map[fyne.KeyName]string
}

var macShortcutLabels = shortcutLabelSet{
	alt:           "⌥",
	control:       "⌃",
	shift:         "⇧",
	super:         "⌘",
	modifierStyle: fyne.TextStyle{Symbol: true},
	keyStyle:      fyne.TextStyle{Monospace: true},
	keys: map[fyne.KeyName]string{
		fyne.KeyBackspace: "⌫",
		fyne.KeyDelete:    "⌦",
		fyne.KeyDown:      "↓",
		fyne.KeyEnd:       "↘",
		fyne.KeyEnter:     "↩",
		fyne.KeyEscape:    "⎋",
		fyne.KeyHome:      "↖",
		fyne.KeyLeft:      "←",
		fyne.KeyPageDown:  "⇟",
		fyne.KeyPageUp:    "⇞",
		fyne.KeyReturn:    "↩",
		fyne.KeyRight:     "→",
		fyne.KeySpace:     "␣",
		fyne.KeyTab:       "⇥",
		fyne.KeyUp:        "↑",
	},
}

var otherShortcutLabels = shortcutLabelSet{
	alt:     "Alt+",
	control: "Ctrl+",
	shift:   "Shift+",
	super:   "Super+",
	keys: map[fyne.KeyName]string{
		fyne.KeyBackspace: "Backspace",
		fyne.KeyDelete:    "Del",
		fyne.KeyDown:      "↓",
		fyne.KeyEnd:       "End",
		fyne.KeyEnter:     "Enter",
		fyne.KeyEscape:    "Esc",
		fyne.KeyHome:      "Home",
		fyne.KeyLeft:      "←",
		fyne.KeyPageDown:  "PgDn",
		fyne.KeyPageUp:    "PgUp",
		fyne.KeyReturn:    "Return",
		fyne.KeyRight:     "→",
		fyne.KeySpace:     "Space",
		fyne.KeyTab:       "Tab",
		fyne.KeyUp:        "↑",
	},
}
