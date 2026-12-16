//go:build wasm

package browser

import (
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
)

func TestDescribe(t *testing.T) {
	for _, tt := range []struct{ role, label, name, speech string }{
		{"button", "Save", "Save", "Save, button"},
		{"button", "", "", "button"},
		{"link", "Docs", "Docs", "Docs, link"},
		{"link", "  ", "", "link"},
		{"text", "Hello", "Hello", "Hello"},
		{"text", "", "", ""},
		{"container", "Container", "", ""},
		{"slider", "Volume", "Volume", "Volume"},
		{"", " Name ", "Name", "Name"},
	} {
		name, speech := Describe(tt.role, tt.label)
		assert.Equal(t, tt.name, name, tt.role+"/"+tt.label)
		assert.Equal(t, tt.speech, speech, tt.role+"/"+tt.label)
	}
}

type fakeClock struct {
	now   time.Time
	due   time.Time
	timer func()
	wait  time.Duration
}

func (c *fakeClock) after(d time.Duration, f func()) {
	c.wait = d
	c.due = c.now.Add(d)
	c.timer = f
}

func (c *fakeClock) fire() {
	if c.due.After(c.now) {
		c.now = c.due
	}
	f := c.timer
	c.timer = nil
	f()
}

func (c *fakeClock) advance(d time.Duration) {
	c.now = c.now.Add(d)
}

type page struct {
	names, said []string
}

func newTestAnnouncer() (*announcer, *fakeClock, *page) {
	clock := &fakeClock{now: time.Unix(1000, 0)}
	p := &page{}
	a := newAnnouncer(
		func(s string) { p.names = append(p.names, s) },
		func(s string) { p.said = append(p.said, s) },
		func() time.Time { return clock.now }, clock.after)
	return a, clock, p
}

func moved(name string) Focus {
	return Focus{Name: name, Speech: name + ", button", Moved: true}
}

func TestAnnouncer_ActsAtOnceAfterAQuietGap(t *testing.T) {
	a, clock, p := newTestAnnouncer()

	a.update(moved("Save"))

	assert.Equal(t, []string{"Save"}, p.names)
	assert.Equal(t, []string{"Save, button"}, p.said)
	assert.Nil(t, clock.timer)
}

func TestAnnouncer_WaitsUntilFocusIsStill(t *testing.T) {
	a, clock, p := newTestAnnouncer()

	a.update(moved("One"))
	clock.advance(50 * time.Millisecond)
	a.update(moved("Two"))
	clock.advance(200 * time.Millisecond)
	a.update(moved("Three"))
	assert.Equal(t, []string{"One, button"}, p.said)

	clock.fire()
	assert.Equal(t, []string{"One, button"}, p.said, "focus moved 50 ms before the first timer")
	assert.Equal(t, 200*time.Millisecond, clock.wait)

	clock.fire()
	assert.Equal(t, []string{"One", "Three"}, p.names)
	assert.Equal(t, []string{"One, button", "Three, button "}, p.said)
	assert.Nil(t, clock.timer)
}

func TestAnnouncer_DropsSpeechWhenFocusMovesToSomethingUnnamed(t *testing.T) {
	a, clock, p := newTestAnnouncer()

	a.update(moved("A"))
	clock.advance(50 * time.Millisecond)
	a.update(moved("B"))
	a.update(Focus{Moved: true})
	clock.fire()

	assert.Equal(t, []string{"A, button"}, p.said)
	assert.Equal(t, []string{"A", ""}, p.names)
}

func TestAnnouncer_RenamesWithoutSpeakingWhenFocusStays(t *testing.T) {
	a, clock, p := newTestAnnouncer()

	a.update(moved("Save"))
	clock.advance(time.Second)
	a.update(Focus{Name: "Saved", Speech: "Saved, button"})

	assert.Equal(t, []string{"Save", "Saved"}, p.names)
	assert.Equal(t, []string{"Save, button"}, p.said)
}

func TestAnnouncer_KeepsAMoveThatALaterRenameJoins(t *testing.T) {
	a, clock, p := newTestAnnouncer()

	a.update(moved("One"))
	clock.advance(50 * time.Millisecond)
	a.update(moved("Two"))
	a.update(Focus{Name: "Two!", Speech: "Two!, button"})
	clock.fire()

	assert.Equal(t, []string{"One, button", "Two!, button "}, p.said)
}

func TestAnnouncer_ChangesTheTextWhenTheSameNameRepeats(t *testing.T) {
	a, clock, p := newTestAnnouncer()

	for range 3 {
		a.update(moved("OK"))
		clock.advance(time.Second)
	}

	assert.Equal(t, []string{"OK, button", "OK, button ", "OK, button"}, p.said)
}

func TestAnnouncer_DoesNothingAfterStop(t *testing.T) {
	a, clock, p := newTestAnnouncer()
	a.update(moved("One"))
	a.update(moved("Two"))

	a.stop()
	clock.fire()
	a.update(moved("Three"))

	assert.Equal(t, []string{"One"}, p.names)
	assert.Equal(t, []string{"One, button"}, p.said)
}
