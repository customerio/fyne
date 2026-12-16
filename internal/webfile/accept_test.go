package webfile

import (
	"testing"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/storage"

	"github.com/stretchr/testify/assert"
)

type anyFile struct{}

func (anyFile) Matches(fyne.URI) bool { return true }

func TestAccept(t *testing.T) {
	for name, tc := range map[string]struct {
		filter storage.FileFilter
		want   string
	}{
		"none":       {nil, ""},
		"extensions": {storage.NewExtensionFileFilter([]string{".png", "jpg", ""}), ".png,.jpg"},
		"mime types": {storage.NewMimeTypeFileFilter([]string{"image/*", "text/plain"}), "image/*,text/plain"},
		"custom":     {anyFile{}, ""},
	} {
		t.Run(name, func(t *testing.T) {
			assert.Equal(t, tc.want, Accept(tc.filter))
		})
	}
}
