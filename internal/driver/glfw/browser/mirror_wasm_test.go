//go:build wasm

package browser

import (
	"fmt"
	"slices"
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestAriaRole(t *testing.T) {
	for role, want := range map[string]string{
		"button":    "button",
		"link":      "link",
		"text":      "",
		"container": "group",
		"slider":    "",
		"":          "",
	} {
		assert.Equal(t, want, ariaRole(role), role)
	}
}

type fakeElement struct {
	role, text          string
	x, y, width, height float32
	focusable, disabled bool
}

// fakeDOM keeps the elements in page order and counts every change.
type fakeDOM struct {
	order    []int
	elements map[int]*fakeElement
	active   int
	ops      int
}

func newFakeDOM() *fakeDOM {
	return &fakeDOM{elements: map[int]*fakeElement{}}
}

func (d *fakeDOM) create(id int) { d.ops++; d.elements[id] = &fakeElement{} }

func (d *fakeDOM) remove(id int) {
	d.ops++
	delete(d.elements, id)
	d.order = slices.DeleteFunc(d.order, func(i int) bool { return i == id })
}

func (d *fakeDOM) insertBefore(id, before int) {
	d.ops++
	d.order = slices.DeleteFunc(d.order, func(i int) bool { return i == id })
	at := len(d.order)
	if before != 0 {
		at = slices.Index(d.order, before)
	}
	d.order = slices.Insert(d.order, at, id)
}

func (d *fakeDOM) setRole(id int, role string) { d.ops++; d.elements[id].role = role }
func (d *fakeDOM) setText(id int, text string) { d.ops++; d.elements[id].text = text }
func (d *fakeDOM) setBounds(id int, x, y, w, h float32) {
	d.ops++
	e := d.elements[id]
	e.x, e.y, e.width, e.height = x, y, w, h
}
func (d *fakeDOM) setFocusable(id int, f bool) { d.ops++; d.elements[id].focusable = f }
func (d *fakeDOM) setDisabled(id int, v bool)  { d.ops++; d.elements[id].disabled = v }
func (d *fakeDOM) setActive(id int)            { d.ops++; d.active = id }

// texts returns the elements' text in page order.
func (d *fakeDOM) texts() []string {
	var texts []string
	for _, id := range d.order {
		texts = append(texts, d.elements[id].text)
	}
	return texts
}

type object struct{ name string }

func node(key *object, role string) MirrorNode {
	return MirrorNode{Key: key, Role: role, Label: key.name, Width: 20, Height: 10}
}

func TestMirror_AddsElementsInOrderWithRoleTextAndBounds(t *testing.T) {
	dom := newFakeDOM()
	m := newMirror(dom)
	save, docs := &object{"Save"}, &object{"Docs"}
	m.update([]MirrorNode{
		{Key: save, Role: "button", Label: "Save", X: 20, Y: 40, Width: 100, Height: 30, Focusable: true},
		{Key: docs, Role: "link", Label: "Docs", Disabled: true},
		node(&object{"Hello"}, "text"),
	}, nil, 2)

	assert.Equal(t, []string{"Save", "Docs", "Hello"}, dom.texts())
	first := dom.elements[dom.order[0]]
	assert.Equal(t, fakeElement{role: "button", text: "Save", x: 10, y: 20, width: 50, height: 15, focusable: true}, *first)
	assert.Equal(t, "link", dom.elements[dom.order[1]].role)
	assert.True(t, dom.elements[dom.order[1]].disabled)
	assert.Equal(t, "", dom.elements[dom.order[2]].role)
}

func TestMirror_UnchangedFrameTouchesNothing(t *testing.T) {
	dom := newFakeDOM()
	m := newMirror(dom)
	nodes := []MirrorNode{node(&object{"a"}, "text"), node(&object{"b"}, "button")}
	m.update(nodes, nodes[1].Key, 1)
	dom.ops = 0

	m.update(nodes, nodes[1].Key, 1)

	assert.Zero(t, dom.ops)
}

func TestMirror_RemovesWhatLeft(t *testing.T) {
	dom := newFakeDOM()
	m := newMirror(dom)
	a, b, c := &object{"a"}, &object{"b"}, &object{"c"}
	m.update([]MirrorNode{node(a, "text"), node(b, "text"), node(c, "text")}, nil, 1)
	dom.ops = 0

	m.update([]MirrorNode{node(a, "text"), node(c, "text")}, nil, 1)

	assert.Equal(t, []string{"a", "c"}, dom.texts())
	assert.Equal(t, 1, dom.ops)
	_, ok := m.key(2)
	assert.False(t, ok)
	assert.Len(t, dom.elements, 2)
}

func TestMirror_AddsInTheMiddle(t *testing.T) {
	dom := newFakeDOM()
	m := newMirror(dom)
	a, b, c := &object{"a"}, &object{"b"}, &object{"c"}
	m.update([]MirrorNode{node(a, "text"), node(c, "text")}, nil, 1)

	m.update([]MirrorNode{node(a, "text"), node(b, "text"), node(c, "text")}, nil, 1)

	assert.Equal(t, []string{"a", "b", "c"}, dom.texts())
}

func TestMirror_MovesKeepingElements(t *testing.T) {
	for _, order := range [][]int{{2, 0, 1}, {1, 2, 0}, {2, 1, 0}, {0, 2, 1}, {1, 0, 2}} {
		dom := newFakeDOM()
		m := newMirror(dom)
		objects := []*object{{"a"}, {"b"}, {"c"}}
		m.update([]MirrorNode{node(objects[0], "text"), node(objects[1], "text"), node(objects[2], "text")}, nil, 1)
		ids := slices.Clone(dom.order)

		var nodes []MirrorNode
		var want []string
		var wantIDs []int
		for _, i := range order {
			nodes = append(nodes, node(objects[i], "text"))
			want = append(want, objects[i].name)
			wantIDs = append(wantIDs, ids[i])
		}
		m.update(nodes, nil, 1)

		assert.Equal(t, want, dom.texts(), order)
		assert.Equal(t, wantIDs, dom.order, "the same elements, moved: %v", order)
	}
}

func TestMirror_RenamesAndMovesBoundsInPlace(t *testing.T) {
	dom := newFakeDOM()
	m := newMirror(dom)
	label := &object{"Old"}
	m.update([]MirrorNode{node(label, "text")}, nil, 1)
	id := dom.order[0]
	dom.ops = 0

	n := node(label, "text")
	n.Label = "New"
	n.Y = 30
	m.update([]MirrorNode{n}, nil, 1)

	assert.Equal(t, []int{id}, dom.order)
	assert.Equal(t, "New", dom.elements[id].text)
	assert.Equal(t, float32(30), dom.elements[id].y)
	assert.Equal(t, 2, dom.ops, "one text and one bounds change")
}

func TestMirror_RoleChangeSetsOnlyTheRole(t *testing.T) {
	dom := newFakeDOM()
	m := newMirror(dom)
	o := &object{"x"}
	m.update([]MirrorNode{node(o, "text")}, nil, 1)
	dom.ops = 0

	m.update([]MirrorNode{node(o, "link")}, nil, 1)

	assert.Equal(t, "link", dom.elements[dom.order[0]].role)
	assert.Equal(t, 1, dom.ops)
}

func TestMirror_SameObjectTwiceGetsOneElement(t *testing.T) {
	dom := newFakeDOM()
	m := newMirror(dom)
	a, b := &object{"a"}, &object{"b"}
	m.update([]MirrorNode{node(a, "text"), node(b, "text"), node(a, "text")}, nil, 1)

	assert.Len(t, dom.order, 2)
	assert.ElementsMatch(t, []string{"a", "b"}, dom.texts())
}

func TestMirror_FocusPointsActiveDescendantAtTheFocusedElement(t *testing.T) {
	dom := newFakeDOM()
	m := newMirror(dom)
	a, b, offPage := &object{"a"}, &object{"b"}, &object{"gone"}
	nodes := []MirrorNode{node(a, "button"), node(b, "button")}

	m.update(nodes, b, 1)
	assert.Equal(t, dom.order[1], dom.active)
	key, ok := m.key(dom.active)
	assert.True(t, ok)
	assert.Same(t, b, key)

	m.update(nodes, a, 1)
	assert.Equal(t, dom.order[0], dom.active)

	m.update(nodes, offPage, 1)
	assert.Zero(t, dom.active, "focus on something the mirror doesn't hold")

	m.update(nodes, a, 1)
	m.update(nodes, nil, 1)
	assert.Zero(t, dom.active)

	m.update(nodes, b, 1)
	m.update([]MirrorNode{node(a, "button")}, b, 1)
	assert.Zero(t, dom.active, "the focused element was removed")
}

// TestMirror_NothingFocusedInALargeTree uses 2000 nodes because Go 1.26's
// js/wasm faults on a nil interface key in a map of more than 896 entries.
func TestMirror_NothingFocusedInALargeTree(t *testing.T) {
	dom := newFakeDOM()
	m := newMirror(dom)
	nodes := benchmarkNodes(2000)

	m.update(nodes, nil, 1)

	assert.Len(t, dom.order, 2000)
	assert.Zero(t, dom.active)
}

func TestMirror_EmptyFrameRemovesEverything(t *testing.T) {
	dom := newFakeDOM()
	m := newMirror(dom)
	a := &object{"a"}
	m.update([]MirrorNode{node(a, "button")}, a, 1)

	m.update(nil, nil, 1)

	assert.Empty(t, dom.order)
	assert.Empty(t, dom.elements)
	assert.Zero(t, dom.active)
	assert.Nil(t, m.first)
	assert.Nil(t, m.last)
}

// countDOM only counts, so benchmarks measure the diff and the calls it makes.
type countDOM struct{ ops int }

func (d *countDOM) create(int)                                        { d.ops++ }
func (d *countDOM) remove(int)                                        { d.ops++ }
func (d *countDOM) insertBefore(int, int)                             { d.ops++ }
func (d *countDOM) setRole(int, string)                               { d.ops++ }
func (d *countDOM) setText(int, string)                               { d.ops++ }
func (d *countDOM) setBounds(int, float32, float32, float32, float32) { d.ops++ }
func (d *countDOM) setFocusable(int, bool)                            { d.ops++ }
func (d *countDOM) setDisabled(int, bool)                             { d.ops++ }
func (d *countDOM) setActive(int)                                     { d.ops++ }

func benchmarkNodes(n int) []MirrorNode {
	nodes := make([]MirrorNode, n)
	for i := range nodes {
		nodes[i] = MirrorNode{Key: &object{fmt.Sprint(i)}, Role: "text", Label: fmt.Sprint(i), Y: float32(i * 20), Width: 100, Height: 20}
	}
	return nodes
}

func BenchmarkMirror_Unchanged2000(b *testing.B) {
	m := newMirror(&countDOM{})
	nodes := benchmarkNodes(2000)
	m.update(nodes, nil, 1)
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		m.update(nodes, nil, 1)
	}
}

// BenchmarkMirror_Scrolled2000 moves every element, as a scroll does.
func BenchmarkMirror_Scrolled2000(b *testing.B) {
	m := newMirror(&countDOM{})
	nodes := benchmarkNodes(2000)
	m.update(nodes, nil, 1)
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		for j := range nodes {
			nodes[j].Y++
		}
		m.update(nodes, nil, 1)
	}
}
