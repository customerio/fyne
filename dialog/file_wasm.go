//go:build wasm || js

package dialog

import (
	"errors"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/internal/webfile"
	"fyne.io/fyne/v2/storage"
)

func (f *fileDialog) loadPlaces() []fyne.CanvasObject {
	return nil
}

func isHidden(file fyne.URI) bool {
	return false
}

// errNoMatchingFile is returned when the browser's picker let the person
// choose a file the dialog's filter does not accept.
var errNoMatchingFile = errors.New("the chosen file does not match the dialog's filter")

// fileOpenOSOverride opens the browser's file picker for a file and closes a
// folder dialog with no folder, because a page sees no file system to browse.
func fileOpenOSOverride(f *FileDialog) bool {
	f.shownByPlatform = true
	if f.isDirectory() {
		if f.onClosedCallback != nil {
			f.onClosedCallback(false)
		}
		if callback, ok := f.callback.(func(fyne.ListableURI, error)); ok {
			callback(nil, nil)
		}
		return true
	}
	callback, _ := f.callback.(func(fyne.URIReadCloser, error))
	webfile.Pick(webfile.Accept(f.filter), false, func(uris []fyne.URI) {
		fyne.Do(func() {
			matched := webfile.Matching(uris, f.filter)
			if f.onClosedCallback != nil {
				f.onClosedCallback(len(matched) > 0)
			}
			if callback == nil {
				return
			}
			switch {
			case len(matched) > 0:
				callback(storage.Reader(matched[0]))
			case len(uris) > 0:
				callback(nil, errNoMatchingFile)
			default:
				callback(nil, nil)
			}
		})
	})
	return true
}

// fileSaveOSOverride hands the callback a writer at once, which offers what
// is written as a download when it is closed, because the browser asks where
// to save it.
func fileSaveOSOverride(f *FileDialog) bool {
	f.shownByPlatform = true
	callback, _ := f.callback.(func(fyne.URIWriteCloser, error))
	if f.onClosedCallback != nil {
		f.onClosedCallback(true)
	}
	if callback != nil {
		callback(storage.Writer(webfile.DownloadURI(f.initialFileName)))
	}
	return true
}

func (f *fileDialog) getPlaces() []favoriteItem {
	return []favoriteItem{}
}

func getFavoriteLocation(homeURI fyne.URI, name string) (fyne.URI, error) {
	return nil, nil
}
