package webfile

import (
	"strings"

	"fyne.io/fyne/v2/storage"
)

// Accept returns the accept attribute of a file input for filter, or "" for
// any file, because a browser offers only the extensions and MIME types it is
// given.
func Accept(filter storage.FileFilter) string {
	switch f := filter.(type) {
	case *storage.ExtensionFileFilter:
		exts := make([]string, 0, len(f.Extensions))
		for _, ext := range f.Extensions {
			if ext == "" {
				continue
			}
			if !strings.HasPrefix(ext, ".") {
				ext = "." + ext
			}
			exts = append(exts, ext)
		}
		return strings.Join(exts, ",")
	case *storage.MimeTypeFileFilter:
		return strings.Join(f.MimeTypes, ",")
	}
	return ""
}
