//go:build wasm

package browser

import (
	"syscall/js"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
)

// fakeClipboard stands in for navigator.clipboard, with readText and
// writeText promises the test settles, and counts the reads.
type fakeClipboard struct {
	reads                     int
	resolve, reject           js.Value
	resolveWrite, rejectWrite js.Value
}

func useFakeClipboard(t *testing.T) *fakeClipboard {
	f := &fakeClipboard{}
	read := js.FuncOf(func(js.Value, []js.Value) any {
		f.reads++
		f.resolve, f.reject = pending()
		return f.resolve.Get("promise")
	})
	write := js.FuncOf(func(js.Value, []js.Value) any {
		f.resolveWrite, f.rejectWrite = pending()
		return f.resolveWrite.Get("promise")
	})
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

// pending returns the resolve and reject of a promise that stays unsettled
// until the test calls one, as readText does while a permission prompt is up,
// with the promise kept on resolve as "promise".
func pending() (resolve, reject js.Value) {
	executor := js.FuncOf(func(_ js.Value, args []js.Value) any {
		resolve, reject = args[0], args[1]
		return nil
	})
	defer executor.Release()
	promise := js.Global().Get("Promise").New(executor)
	resolve.Set("promise", promise)
	return resolve, reject
}

func targetWindow(t *testing.T) *Window {
	w := &Window{events: newEventQueue()}
	t.Cleanup(w.events.close)
	setReadTarget(w)
	t.Cleanup(func() { dropReadTarget(w) })
	return w
}

func reader(pasted chan<- string) func(Paste) {
	return func(p Paste) {
		text, _ := p.Text()
		pasted <- text
	}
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

// settle lets the promise callbacks run, because they run only once Go
// yields to the JavaScript event loop.
func settle() {
	time.Sleep(10 * time.Millisecond)
}

func TestGetClipboardStringIsHonestAndNeverReads(t *testing.T) {
	f := useFakeClipboard(t)

	assert.Equal(t, "", GetClipboardString())
	_, ok := KnownClipboardString()
	assert.False(t, ok, "unknown, not empty")
	assert.Equal(t, 0, f.reads, "only ReadClipboard asks the browser")
}

func TestReadClipboardNeverWaitsOnAPermissionPrompt(t *testing.T) {
	f := useFakeClipboard(t)
	targetWindow(t)
	first, latest := make(chan string, 1), make(chan string, 1)

	ReadClipboard(reader(first))
	ReadClipboard(reader(latest))
	assert.Equal(t, 1, f.reads, "a read already waiting starts no second one")
	assertNoPaste(t, latest)

	f.resolve.Invoke("granted text")
	assert.Equal(t, "granted text", waitForPaste(t, latest), "the latest asker gets the granted read")
	assertNoPaste(t, first)
	text, ok := KnownClipboardString()
	assert.True(t, ok)
	assert.Equal(t, "granted text", text, "and the page then knows it")
}

func TestReadClipboardTreatsADeniedReadAsEmpty(t *testing.T) {
	f := useFakeClipboard(t)
	targetWindow(t)
	pasted := make(chan string, 1)

	ReadClipboard(reader(pasted))
	f.reject.Invoke(js.Global().Get("Error").New("NotAllowedError"))
	assertNoPaste(t, pasted)

	ReadClipboard(reader(pasted))
	assert.Equal(t, 2, f.reads, "a settled read lets the next one ask again")
}

func TestReadClipboardPastesNothingForAnEmptyClipboard(t *testing.T) {
	f := useFakeClipboard(t)
	targetWindow(t)
	pasted := make(chan string, 1)

	ReadClipboard(reader(pasted))
	f.resolve.Invoke("")
	assertNoPaste(t, pasted)
}

func TestReadClipboardIsDroppedWhenAPasteOrCopyLandedFirst(t *testing.T) {
	f := useFakeClipboard(t)
	targetWindow(t)
	pasted := make(chan string, 1)

	ReadClipboard(reader(pasted))
	newPaste("pasted while the prompt was up")
	f.resolve.Invoke("older")
	assertNoPaste(t, pasted)

	forgetClipboard()
	ReadClipboard(reader(pasted))
	SetClipboardString("copied while the prompt was up")
	f.resolve.Invoke("older")
	assertNoPaste(t, pasted)
}

func TestReadClipboardIsDroppedAfterANewerPasteEvenOnceThePageLostFocus(t *testing.T) {
	f := useFakeClipboard(t)
	w := targetWindow(t)
	pasted := make(chan string, 1)

	ReadClipboard(reader(pasted))
	w.pasted(newPaste("pasted while the prompt was up"))
	forgetClipboard()
	f.resolve.Invoke("older")
	assertNoPaste(t, pasted)

	ReadClipboard(reader(pasted))
	f.resolve.Invoke("granted text")
	assert.Equal(t, "granted text", waitForPaste(t, pasted), "a read with no newer paste is still delivered")
}

func TestReadClipboardAskedAfterANewerPasteReadsAgain(t *testing.T) {
	f := useFakeClipboard(t)
	w := targetWindow(t)
	first, latest := make(chan string, 1), make(chan string, 1)

	ReadClipboard(reader(first))
	w.pasted(newPaste("pasted while the prompt was up"))
	forgetClipboard()
	ReadClipboard(reader(latest))
	f.resolve.Invoke("older")
	settle()
	assert.Equal(t, 2, f.reads, "the stale read starts a fresh one for the latest asker")
	assertNoPaste(t, latest)

	f.resolve.Invoke("current")
	assert.Equal(t, "current", waitForPaste(t, latest))
	assertNoPaste(t, first)
	assert.Equal(t, 2, f.reads)
}

func TestReadClipboardAskedAfterANewerCopyReadsAgain(t *testing.T) {
	f := useFakeClipboard(t)
	targetWindow(t)
	first, latest := make(chan string, 1), make(chan string, 1)

	ReadClipboard(reader(first))
	SetClipboardString("copied while the prompt was up")
	ReadClipboard(reader(latest))
	f.resolve.Invoke("older")
	settle()
	assert.Equal(t, 2, f.reads, "the stale read starts a fresh one for the latest asker")
	assertNoPaste(t, latest)

	f.resolve.Invoke("current")
	assert.Equal(t, "current", waitForPaste(t, latest))
	assertNoPaste(t, first)
	assert.Equal(t, 2, f.reads)
}

func TestSetClipboardStringIsKnownOnlyOnceTheBrowserTakesIt(t *testing.T) {
	f := useFakeClipboard(t)

	SetClipboardString("copied")
	_, ok := KnownClipboardString()
	assert.False(t, ok, "not yet written")
	f.resolveWrite.Invoke()
	settle()
	text, ok := KnownClipboardString()
	assert.True(t, ok)
	assert.Equal(t, "copied", text)

	SetClipboardString("refused")
	f.rejectWrite.Invoke(js.Global().Get("Error").New("NotAllowedError"))
	settle()
	_, ok = KnownClipboardString()
	assert.False(t, ok, "a refused write leaves the clipboard unknown")

	SetClipboardString("first")
	firstWrite := f.resolveWrite
	SetClipboardString("second")
	f.resolveWrite.Invoke()
	firstWrite.Invoke()
	settle()
	text, _ = KnownClipboardString()
	assert.Equal(t, "second", text, "an earlier write resolving late is not the clipboard")
}

func TestKnownClipboardIsForgottenWhenThePageLosesFocus(t *testing.T) {
	useFakeClipboard(t)

	newPaste("pasted")
	text, ok := KnownClipboardString()
	assert.True(t, ok)
	assert.Equal(t, "pasted", text)

	forgetClipboard()
	_, ok = KnownClipboardString()
	assert.False(t, ok, "another app may have copied while the page lacked focus")
}

func TestReadClipboardWithNoClipboardAPIDoesNothing(t *testing.T) {
	saved := clipboard
	clipboard = js.Undefined()
	forgetClipboard()
	defer func() { clipboard = saved }()

	ReadClipboard(func(Paste) { t.Fatal("delivered") })
	SetClipboardString("nowhere")
	assert.Equal(t, "", GetClipboardString())
}
