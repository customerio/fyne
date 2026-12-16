package widget

import "fyne.io/fyne/v2/internal/goos"

// shortcutLabels follows the system the browser runs on, because a web app is
// built once for every system.
var shortcutLabels = browserShortcutLabels()

func browserShortcutLabels() shortcutLabelSet {
	if goos.BrowserOnMac() {
		return macShortcutLabels
	}
	return otherShortcutLabels
}
