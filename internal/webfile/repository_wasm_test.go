//go:build wasm

package webfile

import (
	"io"
	"syscall/js"
	"testing"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/storage"
	"fyne.io/fyne/v2/storage/repository"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func newFile(t *testing.T, name string, data []byte) js.Value {
	t.Helper()
	bytes := uint8Array.New(len(data))
	js.CopyBytesToJS(bytes, data)
	return js.Global().Get("File").New([]any{bytes}, name)
}

func TestAddedFileReadsThroughStorage(t *testing.T) {
	repository.Register(Scheme, Repository())
	data := make([]byte, 2*chunkSize+123)
	for i := range data {
		data[i] = byte(i % 251)
	}

	u := Add(newFile(t, "notes and more.txt", data))
	assert.Equal(t, Scheme, u.Scheme())
	assert.Equal(t, "notes and more.txt", u.Name())
	assert.Equal(t, ".txt", u.Extension())

	parsed, err := storage.ParseURI(u.String())
	require.NoError(t, err)
	ok, err := storage.CanRead(parsed)
	require.NoError(t, err)
	assert.True(t, ok)

	r, err := storage.Reader(parsed)
	require.NoError(t, err)
	got, err := io.ReadAll(r)
	require.NoError(t, err)
	assert.Equal(t, data, got)
	assert.NoError(t, r.Close())
}

func TestAddAllHoldsEveryFile(t *testing.T) {
	list := js.Global().Get("Array").New(newFile(t, "a.png", []byte{1}), newFile(t, "b.png", []byte{2, 3}))

	uris := AddAll(list)
	require.Len(t, uris, 2)
	assert.Equal(t, "a.png", uris[0].Name())
	assert.Equal(t, "b.png", uris[1].Name())
	assert.NotEqual(t, uris[0].String(), uris[1].String())
	assert.Nil(t, AddAll(js.Null()))
}

func TestDeletedFileIsNoLongerReadable(t *testing.T) {
	u := Add(newFile(t, "gone.txt", []byte("x")))
	require.NoError(t, files.Delete(u))

	ok, err := files.Exists(u)
	require.NoError(t, err)
	assert.False(t, ok)
	_, err = files.Reader(u)
	assert.ErrorIs(t, err, errNotHeld)
	assert.ErrorIs(t, files.Delete(u), errNotHeld)
}

func blobText(t *testing.T, blob js.Value) string {
	t.Helper()
	data, err := await(blob.Call("arrayBuffer"))
	require.NoError(t, err)
	bytes := uint8Array.New(data)
	got := make([]byte, bytes.Length())
	js.CopyBytesToGo(got, bytes)
	return string(got)
}

func TestClosingAWriterOffersADownload(t *testing.T) {
	var gotName string
	var gotBlob js.Value
	downloads := 0
	saved := download
	download = func(name string, blob js.Value) error {
		downloads++
		gotName, gotBlob = name, blob
		return nil
	}
	defer func() { download = saved }()

	u := DownloadURI("report 1.csv")
	assert.Equal(t, "report 1.csv", u.Name())
	exists, err := files.Exists(u)
	require.NoError(t, err)
	assert.False(t, exists)

	w, err := files.Writer(u)
	require.NoError(t, err)
	_, err = w.Write([]byte("a,b\n"))
	require.NoError(t, err)
	_, err = w.Write([]byte("1,2\n"))
	require.NoError(t, err)
	assert.Zero(t, downloads)
	assert.Len(t, w.(*writer).parts, 2, "each write is its own part")

	require.NoError(t, w.Close())
	require.NoError(t, w.Close())
	assert.Equal(t, 1, downloads)
	assert.Nil(t, w.(*writer).parts, "the parts are let go once the blob holds them")
	assert.Equal(t, "report 1.csv", gotName)
	assert.Equal(t, "a,b\n1,2\n", blobText(t, gotBlob))
	_, err = w.Write([]byte("late"))
	assert.ErrorIs(t, err, io.ErrClosedPipe)

	assert.Equal(t, "download", DownloadURI("").Name())
}

func TestOnlyADownloadURIIsWritable(t *testing.T) {
	picked := Add(newFile(t, "picked.txt", []byte("x")))

	ok, err := files.CanWrite(picked)
	require.NoError(t, err)
	assert.False(t, ok)
	_, err = files.Writer(picked)
	assert.ErrorIs(t, err, errNotDownload)

	ok, err = files.CanWrite(DownloadURI("out.txt"))
	require.NoError(t, err)
	assert.True(t, ok)
}

func TestMatchingLetsGoOfFilesTheFilterRejects(t *testing.T) {
	png := Add(newFile(t, "a.png", []byte{1}))
	txt := Add(newFile(t, "b.txt", []byte{2}))

	got := Matching([]fyne.URI{png, txt}, storage.NewExtensionFileFilter([]string{".png"}))

	assert.Equal(t, []fyne.URI{png}, got)
	held, _ := files.Exists(txt)
	assert.False(t, held)
	assert.Equal(t, []fyne.URI{png}, Matching([]fyne.URI{png}, nil))
}
