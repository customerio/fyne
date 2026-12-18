package dialog

import (
	"errors"
	"strings"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/lang"
	"fyne.io/fyne/v2/widget"
)

// newSaveNameForm returns a form that asks what the file of a save dialog should be called, for
// platforms that cannot show their own save dialog, and the entry the name is typed into.
// The callback is passed the trimmed name and true when the user saves, or false when they cancel -
// with the button or by pressing Escape. The title, button labels and initial name of the file
// dialog are used where they are set.
func newSaveNameForm(f *FileDialog, callback func(name string, save bool)) (*FormDialog, *saveNameEntry) {
	title := lang.L("Save") + " " + lang.L("File")
	if f.titleText != "" {
		title = f.titleText
	}
	confirm := lang.L("Save")
	if f.confirmText != "" {
		confirm = f.confirmText
	}
	dismiss := lang.L("Cancel")
	if f.dismissText != "" {
		dismiss = f.dismissText
	}
	name := f.initialFileName
	if name == "" {
		name = defaultSaveName(f.filter)
	}

	entry := &saveNameEntry{}
	entry.ExtendBaseWidget(entry)
	entry.SetText(name)
	entry.SetPlaceHolder(lang.L("Enter filename"))
	entry.Validator = func(s string) error {
		if strings.TrimSpace(s) == "" {
			return errors.New(lang.L("Enter filename"))
		}
		return nil
	}

	items := []*widget.FormItem{widget.NewFormItem(lang.X("file.name", "Name"), entry)}
	d := NewForm(title, confirm, dismiss, items, func(save bool) {
		callback(strings.TrimSpace(entry.Text), save)
	}, f.parent)
	entry.OnSubmitted = func(string) { d.Submit() }
	entry.onEscape = d.Hide

	// Escape should also cancel while a button has the focus, after tabbing from the entry
	dismissBtn := newSaveNameButton(d.cancel, d.Hide)
	confirmBtn := newSaveNameButton(d.confirm, d.Hide)
	d.dismiss, d.cancel, d.confirm = &dismissBtn.Button, &dismissBtn.Button, &confirmBtn.Button
	d.setButtons(container.NewGridWithColumns(2, dismissBtn, confirmBtn))
	return d, entry
}

// saveNameEntry is an entry that cancels its form when Escape is pressed.
type saveNameEntry struct {
	widget.Entry
	onEscape func()
}

// TypedKey is called if a key event happens while this entry is focused.
func (e *saveNameEntry) TypedKey(key *fyne.KeyEvent) {
	if key.Name == fyne.KeyEscape && e.onEscape != nil {
		e.onEscape()
		return
	}

	e.Entry.TypedKey(key)
}

// saveNameButton is a button that cancels its form when Escape is pressed.
type saveNameButton struct {
	widget.Button
	onEscape func()
}

// newSaveNameButton returns a button that looks and acts like b, apart from calling onEscape when
// Escape is pressed.
func newSaveNameButton(b *widget.Button, onEscape func()) *saveNameButton {
	btn := &saveNameButton{onEscape: onEscape}
	btn.Text, btn.Icon, btn.Importance, btn.OnTapped = b.Text, b.Icon, b.Importance, b.OnTapped
	btn.ExtendBaseWidget(btn)
	if b.Disabled() {
		btn.Disable()
	}
	return btn
}

// TypedKey is called if a key event happens while this button is focused.
func (b *saveNameButton) TypedKey(key *fyne.KeyEvent) {
	if key.Name == fyne.KeyEscape && b.onEscape != nil {
		b.onEscape()
		return
	}

	b.Button.TypedKey(key)
}
