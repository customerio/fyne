package dialog

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/test"
)

func TestSaveNameForm_Title(t *testing.T) {
	w := test.NewTempWindow(t, nil)
	f := NewFileSave(func(fyne.URIWriteCloser, error) {}, w)

	d, _ := newSaveNameForm(f, func(string, bool) {})
	assert.Equal(t, "Save File", d.title)

	f.SetTitleText("Export theme")
	d, _ = newSaveNameForm(f, func(string, bool) {})
	assert.Equal(t, "Export theme", d.title)
}

func TestSaveNameForm_ButtonText(t *testing.T) {
	w := test.NewTempWindow(t, nil)
	f := NewFileSave(func(fyne.URIWriteCloser, error) {}, w)

	d, _ := newSaveNameForm(f, func(string, bool) {})
	assert.Equal(t, "Save", d.confirm.Text)
	assert.Equal(t, "Cancel", d.cancel.Text)

	f.SetConfirmText("Export")
	f.SetDismissText("Not now")
	d, _ = newSaveNameForm(f, func(string, bool) {})
	assert.Equal(t, "Export", d.confirm.Text)
	assert.Equal(t, "Not now", d.cancel.Text)
}

func TestSaveNameForm_Name(t *testing.T) {
	w := test.NewTempWindow(t, nil)
	f := NewFileSave(func(fyne.URIWriteCloser, error) {}, w)

	_, entry := newSaveNameForm(f, func(string, bool) {})
	assert.Equal(t, "Untitled", entry.Text)

	f.SetFileName("theme.json")
	_, entry = newSaveNameForm(f, func(string, bool) {})
	assert.Equal(t, "theme.json", entry.Text)
}

func TestSaveNameForm_Save(t *testing.T) {
	w := test.NewTempWindow(t, nil)
	f := NewFileSave(func(fyne.URIWriteCloser, error) {}, w)
	f.SetFileName("theme.json")
	calls := 0
	var saved string
	d, entry := newSaveNameForm(f, func(name string, save bool) {
		calls++
		if save {
			saved = name
		}
	})
	d.Show()
	w.Canvas().Focus(entry)

	test.Type(entry, " ")
	entry.TypedKey(&fyne.KeyEvent{Name: fyne.KeyReturn})

	assert.Equal(t, 1, calls)
	assert.Equal(t, "theme.json", saved)
	assert.True(t, d.win.Hidden)
}

func TestSaveNameForm_SaveButton(t *testing.T) {
	w := test.NewTempWindow(t, nil)
	f := NewFileSave(func(fyne.URIWriteCloser, error) {}, w)
	calls := 0
	saved := false
	d, entry := newSaveNameForm(f, func(_ string, save bool) {
		calls++
		saved = save
	})
	d.Show()

	entry.SetText(" ")
	assert.True(t, d.confirm.Disabled())
	entry.SetText("theme.json")
	assert.False(t, d.confirm.Disabled())
	test.Tap(d.confirm)

	assert.Equal(t, 1, calls)
	assert.True(t, saved)
	assert.True(t, d.win.Hidden)
}

func TestSaveNameForm_EscapeCancels(t *testing.T) {
	w := test.NewTempWindow(t, nil)
	f := NewFileSave(func(fyne.URIWriteCloser, error) {}, w)
	calls := 0
	saved := true
	d, entry := newSaveNameForm(f, func(_ string, save bool) {
		calls++
		saved = save
	})
	d.Show()
	w.Canvas().Focus(entry)

	w.Canvas().Focused().TypedKey(&fyne.KeyEvent{Name: fyne.KeyEscape})

	assert.Equal(t, 1, calls)
	assert.False(t, saved)
	assert.True(t, d.win.Hidden)
}

func TestSaveNameForm_EscapeCancelsFromButton(t *testing.T) {
	w := test.NewTempWindow(t, nil)
	f := NewFileSave(func(fyne.URIWriteCloser, error) {}, w)
	calls := 0
	saved := true
	d, entry := newSaveNameForm(f, func(_ string, save bool) {
		calls++
		saved = save
	})
	d.Show()
	w.Canvas().Focus(entry)

	test.FocusNext(w.Canvas())
	assert.IsType(t, &saveNameButton{}, w.Canvas().Focused())
	w.Canvas().Focused().TypedKey(&fyne.KeyEvent{Name: fyne.KeyEscape})

	assert.Equal(t, 1, calls)
	assert.False(t, saved)
	assert.True(t, d.win.Hidden)
}

func TestSaveNameForm_SpaceOnButtonStillTaps(t *testing.T) {
	w := test.NewTempWindow(t, nil)
	f := NewFileSave(func(fyne.URIWriteCloser, error) {}, w)
	calls := 0
	saved := true
	d, entry := newSaveNameForm(f, func(_ string, save bool) {
		calls++
		saved = save
	})
	d.Show()
	w.Canvas().Focus(entry)

	test.FocusNext(w.Canvas())
	w.Canvas().Focused().TypedKey(&fyne.KeyEvent{Name: fyne.KeySpace})

	assert.Equal(t, 1, calls)
	assert.False(t, saved)
	assert.True(t, d.win.Hidden)
}
