//go:build wasm

package browser

import (
	"strings"
	"sync"
	"syscall/js"
	"time"
)

const (
	setAttribute       = "setAttribute"
	removeAttribute    = "removeAttribute"
	roleAttribute      = "role"
	labelAttribute     = "aria-label"
	keyboardInputLabel = "Keyboard input"
	announceGap        = 250 * time.Millisecond
)

// Focus names the focused object for the textarea and gives the text the live
// region reads, which it reads only when Moved.
type Focus struct {
	Name   string
	Speech string
	Moved  bool
}

// Describe returns an accessible object's name and speech, both empty for a
// container because its label is always "Container" and names no content.
func Describe(role, label string) (name, speech string) {
	label = strings.TrimSpace(label)
	switch role {
	case "container":
		return "", ""
	case "button", "link":
		if label == "" {
			return "", role
		}
		return label, label + ", " + role
	default:
		return label, label
	}
}

// SetFocus acts at once after announceGap of quiet and otherwise once focus has
// been still that long, so holding Tab speaks only where it stops.
func (w *Window) SetFocus(f Focus) {
	if w.announcer != nil {
		w.announcer.update(f)
	}
}

func nameApp(app js.Value, title string) {
	if title == "" {
		app.Call(removeAttribute, roleAttribute)
		app.Call(removeAttribute, labelAttribute)
		return
	}
	app.Call(setAttribute, roleAttribute, "application")
	app.Call(setAttribute, labelAttribute, title)
}

func (w *Window) addLiveRegion() {
	region := document.Call("createElement", "div")
	region.Call(setAttribute, roleAttribute, "status")
	region.Call(setAttribute, "aria-live", "polite")
	region.Call(setAttribute, "aria-atomic", "true")
	region.Set("style", "position: absolute; width: 1px; height: 1px; margin: -1px; padding: 0; "+
		"border: 0; overflow: hidden; clip-path: inset(50%); white-space: nowrap;")
	document.Get("body").Call("appendChild", region)

	w.announcer = newAnnouncer(func(name string) {
		if name == "" {
			name = keyboardInputLabel
		}
		if !w.textInput.IsUndefined() {
			w.textInput.Call(setAttribute, labelAttribute, name)
		}
	}, func(text string) {
		region.Set("textContent", text)
	}, time.Now, func(d time.Duration, f func()) { time.AfterFunc(d, f) })
	w.removeLiveRegion = func() {
		w.announcer.stop()
		region.Call("remove")
	}
}

type announcer struct {
	mu         sync.Mutex
	rename     func(string)
	say        func(string)
	now        func() time.Time
	after      func(time.Duration, func())
	lastChange time.Time
	pending    *Focus
	waiting    bool
	stopped    bool
	repeat     bool
}

func newAnnouncer(rename, say func(string), now func() time.Time, after func(time.Duration, func())) *announcer {
	return &announcer{rename: rename, say: say, now: now, after: after}
}

func (a *announcer) update(f Focus) {
	a.mu.Lock()
	defer a.mu.Unlock()
	if a.stopped {
		return
	}
	now := a.now()
	quiet := now.Sub(a.lastChange) >= announceGap
	a.lastChange = now
	if a.pending != nil {
		f.Moved = f.Moved || a.pending.Moved
	}
	a.pending = &f
	if a.waiting {
		return
	}
	if quiet {
		a.flushLocked()
		return
	}
	a.waiting = true
	a.after(announceGap, a.fire)
}

func (a *announcer) fire() {
	a.mu.Lock()
	defer a.mu.Unlock()
	a.waiting = false
	if a.stopped || a.pending == nil {
		return
	}
	if wait := a.lastChange.Add(announceGap).Sub(a.now()); wait > 0 {
		a.waiting = true
		a.after(wait, a.fire)
		return
	}
	a.flushLocked()
}

// flushLocked alternates a trailing no-break space, so the live region's text
// changes and is read again when two objects in a row have the same name.
func (a *announcer) flushLocked() {
	f := *a.pending
	a.pending = nil
	a.rename(f.Name)
	if !f.Moved || f.Speech == "" {
		return
	}
	text := f.Speech
	if a.repeat {
		text += " "
	}
	a.repeat = !a.repeat
	a.say(text)
}

func (a *announcer) stop() {
	a.mu.Lock()
	a.stopped = true
	a.mu.Unlock()
}
