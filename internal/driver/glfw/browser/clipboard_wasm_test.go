//go:build wasm

package browser

import (
	"syscall/js"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
)

// fakeClipboard stands in for navigator.clipboard, with a readText whose
// promise the test settles, and counts the reads.
type fakeClipboard struct {
	reads           int
	resolve, reject js.Value
}

func useFakeClipboard(t *testing.T, readText func(f *fakeClipboard) js.Value) *fakeClipboard {
	f := &fakeClipboard{}
	read := js.FuncOf(func(js.Value, []js.Value) any {
		f.reads++
		return readText(f)
	})
	write := js.FuncOf(func(js.Value, []js.Value) any { return nil })
	fake := js.Global().Get("Object").New()
	fake.Set("readText", read)
	fake.Set("writeText", write)
	saved := clipboard
	clipboard = fake
	forgetClipboard()
	t.Cleanup(func() {
		clipboard = saved
		forgetClipboard()
		reading.Store(false) // a read the test left unsettled never ends
		read.Release()
		write.Release()
	})
	return f
}

// pending returns a promise that stays unsettled until the test calls the
// resolve or reject it keeps, as readText does while a permission prompt is up.
func pending(f *fakeClipboard) js.Value {
	executor := js.FuncOf(func(_ js.Value, args []js.Value) any {
		f.resolve, f.reject = args[0], args[1]
		return nil
	})
	defer executor.Release()
	return js.Global().Get("Promise").New(executor)
}

func pastingWindow(t *testing.T) (*Window, <-chan string) {
	pasted := make(chan string, 4)
	w := &Window{events: newEventQueue()}
	t.Cleanup(w.events.close)
	w.pasteCallback = func(_ *Window, p Paste) {
		text, _ := p.Text()
		pasted <- text
	}
	setReadTarget(w)
	t.Cleanup(func() { dropReadTarget(w) })
	return w, pasted
}

func waitForPaste(t *testing.T, pasted <-chan string) string {
	t.Helper()
	select {
	case text := <-pasted:
		return text
	case <-time.After(time.Second):
		t.Fatal("no paste")
		return ""
	}
}

func assertNoPaste(t *testing.T, pasted <-chan string) {
	t.Helper()
	select {
	case text := <-pasted:
		t.Fatalf("pasted %q", text)
	case <-time.After(50 * time.Millisecond):
	}
}

func TestGetClipboardStringNeverWaitsOnAPermissionPrompt(t *testing.T) {
	f := useFakeClipboard(t, pending)
	_, pasted := pastingWindow(t)

	assert.Equal(t, "", GetClipboardString(), "returns at once while readText is unsettled")
	assert.Equal(t, "", GetClipboardString())
	assert.Equal(t, 1, f.reads, "a read already waiting starts no second one")
	assertNoPaste(t, pasted)

	f.resolve.Invoke("granted text")
	assert.Equal(t, "granted text", waitForPaste(t, pasted), "the granted read arrives as a paste")
	assert.Equal(t, "granted text", GetClipboardString(), "and is then known")
	assert.Equal(t, 1, f.reads)
}

func TestGetClipboardStringTreatsADeniedReadAsEmpty(t *testing.T) {
	f := useFakeClipboard(t, pending)
	_, pasted := pastingWindow(t)

	assert.Equal(t, "", GetClipboardString())
	f.reject.Invoke(js.Global().Get("Error").New("NotAllowedError"))
	assertNoPaste(t, pasted)

	assert.Equal(t, "", GetClipboardString())
	assert.Equal(t, 2, f.reads, "a settled read lets the next one ask again")
}

func TestGetClipboardStringPastesNothingForAnEmptyClipboard(t *testing.T) {
	f := useFakeClipboard(t, pending)
	_, pasted := pastingWindow(t)

	GetClipboardString()
	f.resolve.Invoke("")
	assertNoPaste(t, pasted)
}

func TestGetClipboardStringAnswersWhatThePageSawUntilItLosesFocus(t *testing.T) {
	f := useFakeClipboard(t, pending)
	pastingWindow(t)

	SetClipboardString("copied")
	assert.Equal(t, "copied", GetClipboardString())
	newPaste("pasted")
	assert.Equal(t, "pasted", GetClipboardString())
	assert.Equal(t, 0, f.reads, "the page's own copy and paste need no read")

	forgetClipboard()
	assert.Equal(t, "", GetClipboardString(), "another app may have copied while the page lacked focus")
	assert.Equal(t, 1, f.reads)
}

func TestGetClipboardStringWithNoClipboardAPIReturnsEmpty(t *testing.T) {
	saved := clipboard
	clipboard = js.Undefined()
	forgetClipboard()
	defer func() { clipboard = saved }()

	assert.Equal(t, "", GetClipboardString())
}
