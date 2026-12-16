//go:build wasm

// Package webfile gives a browser's files to a Fyne app as URIs that storage
// reads, so a picked, dropped or pasted file is read only when the app reads it.
package webfile

import (
	"errors"
	"io"
	"net/url"
	"strconv"
	"strings"
	"sync"
	"syscall/js"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/storage"
	"fyne.io/fyne/v2/storage/repository"
)

// Scheme is the URI scheme the browser's files are read and written under.
const Scheme = "webfile"

// downloadDir is the first path segment of a URI made only to be written, so
// it never names a held file.
const downloadDir = "download"

// chunkSize bounds each read from a file, so reading a large one copies it
// into the app a piece at a time.
const chunkSize = 1 << 20

var (
	_ repository.Repository         = (*fileRepository)(nil)
	_ repository.WritableRepository = (*fileRepository)(nil)
)

var (
	errNotHeld     = errors.New("webfile: no file is held for this URI")
	errNotDownload = errors.New("webfile: only a download URI can be written")
)

var files = &fileRepository{held: map[string]js.Value{}}

// Repository returns the repository of the browser's files, for the app to
// register under Scheme.
func Repository() repository.WritableRepository {
	return files
}

// Add holds file, a JavaScript File or Blob, and returns the URI that reads
// it, named as the file is.
func Add(file js.Value) fyne.URI {
	name := "file"
	if n := file.Get("name"); n.Type() == js.TypeString && n.String() != "" {
		name = n.String()
	}

	files.mu.Lock()
	files.next++
	id := strconv.FormatUint(files.next, 10)
	files.held[id] = file
	files.mu.Unlock()

	return newURI(id, name)
}

// AddAll holds every file in list, a FileList or an array of Files.
func AddAll(list js.Value) []fyne.URI {
	if list.IsUndefined() || list.IsNull() {
		return nil
	}
	n := list.Length()
	uris := make([]fyne.URI, 0, n)
	for i := 0; i < n; i++ {
		uris = append(uris, Add(list.Index(i)))
	}
	return uris
}

// DownloadURI returns a URI that, written and closed, offers what was written
// as a download named name.
func DownloadURI(name string) fyne.URI {
	if name == "" {
		name = "download"
	}
	return newURI(downloadDir, name)
}

const separator = "/"

func newURI(dir, name string) fyne.URI {
	u, _ := storage.ParseURI(Scheme + "://" + separator + dir + separator + url.PathEscape(name))
	return u
}

// idOf returns the first segment of u's path, which names the held file.
func idOf(u fyne.URI) string {
	id, _, _ := strings.Cut(strings.TrimPrefix(u.Path(), separator), separator)
	return id
}

type fileRepository struct {
	mu   sync.Mutex
	held map[string]js.Value
	next uint64
}

func (r *fileRepository) file(u fyne.URI) (js.Value, bool) {
	id := idOf(u)
	r.mu.Lock()
	defer r.mu.Unlock()
	f, ok := r.held[id]
	return f, ok
}

func (r *fileRepository) Exists(u fyne.URI) (bool, error) {
	_, ok := r.file(u)
	return ok, nil
}

func (r *fileRepository) Reader(u fyne.URI) (fyne.URIReadCloser, error) {
	f, ok := r.file(u)
	if !ok {
		return nil, errNotHeld
	}
	return &reader{uri: u, blob: f, size: f.Get("size").Int()}, nil
}

func (r *fileRepository) CanRead(u fyne.URI) (bool, error) {
	return r.Exists(u)
}

func (r *fileRepository) Destroy(string) {
	r.mu.Lock()
	r.held = map[string]js.Value{}
	r.mu.Unlock()
}

// Writer offers what is written to a download URI as a download when it is
// closed, because a page cannot write to the person's disk.
func (*fileRepository) Writer(u fyne.URI) (fyne.URIWriteCloser, error) {
	if !isDownload(u) {
		return nil, errNotDownload
	}
	return &writer{uri: u}, nil
}

func (*fileRepository) CanWrite(u fyne.URI) (bool, error) {
	return isDownload(u), nil
}

func isDownload(u fyne.URI) bool {
	return idOf(u) == downloadDir
}

// Delete lets the browser free a held file.
func (r *fileRepository) Delete(u fyne.URI) error {
	id := idOf(u)
	r.mu.Lock()
	defer r.mu.Unlock()
	if _, ok := r.held[id]; !ok {
		return errNotHeld
	}
	delete(r.held, id)
	return nil
}

var uint8Array = js.Global().Get("Uint8Array")

// reader must not be read from a JavaScript event handler, because each
// chunk waits on a promise that only resolves once the handler returns.
type reader struct {
	uri  fyne.URI
	blob js.Value
	size int
	off  int
	buf  []byte
}

func (r *reader) Read(p []byte) (int, error) {
	if len(r.buf) == 0 {
		if r.off >= r.size {
			return 0, io.EOF
		}
		end := min(r.off+chunkSize, r.size)
		data, err := await(r.blob.Call("slice", r.off, end).Call("arrayBuffer"))
		if err != nil {
			return 0, err
		}
		chunk := uint8Array.New(data)
		r.buf = make([]byte, chunk.Length())
		js.CopyBytesToGo(r.buf, chunk)
		if len(r.buf) == 0 {
			r.off = r.size
			return 0, io.EOF
		}
		r.off += len(r.buf)
	}
	n := copy(p, r.buf)
	r.buf = r.buf[n:]
	return n, nil
}

func (r *reader) Close() error {
	r.buf = nil
	return nil
}

func (r *reader) URI() fyne.URI {
	return r.uri
}

// writer copies each write into its own JavaScript array, so what it writes
// leaves the app's memory as it goes and Close only joins the parts.
type writer struct {
	uri    fyne.URI
	parts  []any
	closed bool
}

func (w *writer) Write(p []byte) (int, error) {
	if w.closed {
		return 0, io.ErrClosedPipe
	}
	part := uint8Array.New(len(p))
	js.CopyBytesToJS(part, p)
	w.parts = append(w.parts, part)
	return len(p), nil
}

func (w *writer) Close() error {
	if w.closed {
		return nil
	}
	w.closed = true
	blob := js.Global().Get("Blob").New(w.parts)
	w.parts = nil
	return download(w.uri.Name(), blob)
}

func (w *writer) URI() fyne.URI {
	return w.uri
}

// Matching keeps the files filter accepts and lets go of the rest, so a file
// the browser's picker let through against the filter never reaches the app.
func Matching(uris []fyne.URI, filter storage.FileFilter) []fyne.URI {
	if filter == nil {
		return uris
	}
	matched := make([]fyne.URI, 0, len(uris))
	for _, u := range uris {
		if filter.Matches(u) {
			matched = append(matched, u)
			continue
		}
		_ = files.Delete(u)
	}
	return matched
}

// await must not be called from a JavaScript event handler, because the
// promise settles only after the handler returns.
func await(promise js.Value) (js.Value, error) {
	type result struct {
		value js.Value
		err   error
	}
	done := make(chan result, 1)
	then := js.FuncOf(func(_ js.Value, args []js.Value) any {
		value := js.Undefined()
		if len(args) > 0 {
			value = args[0]
		}
		done <- result{value: value}
		return nil
	})
	defer then.Release()
	catch := js.FuncOf(func(_ js.Value, args []js.Value) any {
		msg := "promise rejected"
		if len(args) > 0 && args[0].Truthy() {
			msg = args[0].Call("toString").String()
		}
		done <- result{err: errors.New(msg)}
		return nil
	})
	defer catch.Release()

	promise.Call("then", then, catch)
	r := <-done
	return r.value, r.err
}
