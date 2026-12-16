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
	style               map[string]string
	focusable, disabled bool
}

// fakeDOM keeps the elements in page order and counts every change.
type fakeDOM struct {
	order    []int
	elements map[int]*fakeElement
	ops      int
}

func newFakeDOM() *fakeDOM {
	return &fakeDOM{elements: map[int]*fakeElement{}}
}

func (d *fakeDOM) create(id int) { d.ops++; d.elements[id] = &fakeElement{style: map[string]string{}} }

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
func (d *fakeDOM) setStyle(id int, property, value string) {
	d.ops++
	if value == "" {
		delete(d.elements[id].style, property)
		return
	}
	d.elements[id].style[property] = value
}
func (d *fakeDOM) setFocusable(id int, f bool) { d.ops++; d.elements[id].focusable = f }
func (d *fakeDOM) setDisabled(id int, v bool)  { d.ops++; d.elements[id].disabled = v }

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
	}, 2)

	assert.Equal(t, []string{"Save", "Docs", "Hello"}, dom.texts())
	first := dom.elements[dom.order[0]]
	assert.Equal(t, fakeElement{role: "button", text: "Save", focusable: true, style: map[string]string{
		"left": "10.00px", "top": "20.00px", "width": "50.00px", "height": "15.00px",
	}}, *first)
	assert.Equal(t, "link", dom.elements[dom.order[1]].role)
	assert.True(t, dom.elements[dom.order[1]].disabled)
	assert.Equal(t, "", dom.elements[dom.order[2]].role)
}

func TestMirror_UnchangedFrameTouchesNothing(t *testing.T) {
	dom := newFakeDOM()
	m := newMirror(dom)
	nodes := []MirrorNode{node(&object{"a"}, "text"), node(&object{"b"}, "button")}
	m.update(nodes, 1)
	dom.ops = 0

	m.update(nodes, 1)

	assert.Zero(t, dom.ops)
}

func TestMirror_RemovesWhatLeft(t *testing.T) {
	dom := newFakeDOM()
	m := newMirror(dom)
	a, b, c := &object{"a"}, &object{"b"}, &object{"c"}
	m.update([]MirrorNode{node(a, "text"), node(b, "text"), node(c, "text")}, 1)
	dom.ops = 0

	m.update([]MirrorNode{node(a, "text"), node(c, "text")}, 1)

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
	m.update([]MirrorNode{node(a, "text"), node(c, "text")}, 1)

	m.update([]MirrorNode{node(a, "text"), node(b, "text"), node(c, "text")}, 1)

	assert.Equal(t, []string{"a", "b", "c"}, dom.texts())
}

func TestMirror_MovesKeepingElements(t *testing.T) {
	for _, order := range [][]int{{2, 0, 1}, {1, 2, 0}, {2, 1, 0}, {0, 2, 1}, {1, 0, 2}} {
		dom := newFakeDOM()
		m := newMirror(dom)
		objects := []*object{{"a"}, {"b"}, {"c"}}
		m.update([]MirrorNode{node(objects[0], "text"), node(objects[1], "text"), node(objects[2], "text")}, 1)
		ids := slices.Clone(dom.order)

		var nodes []MirrorNode
		var want []string
		var wantIDs []int
		for _, i := range order {
			nodes = append(nodes, node(objects[i], "text"))
			want = append(want, objects[i].name)
			wantIDs = append(wantIDs, ids[i])
		}
		m.update(nodes, 1)

		assert.Equal(t, want, dom.texts(), order)
		assert.Equal(t, wantIDs, dom.order, "the same elements, moved: %v", order)
	}
}

func TestMirror_RenamesAndMovesBoundsInPlace(t *testing.T) {
	dom := newFakeDOM()
	m := newMirror(dom)
	label := &object{"Old"}
	m.update([]MirrorNode{node(label, "text")}, 1)
	id := dom.order[0]
	dom.ops = 0

	n := node(label, "text")
	n.Label = "New"
	n.Y = 30
	m.update([]MirrorNode{n}, 1)

	assert.Equal(t, []int{id}, dom.order)
	assert.Equal(t, "New", dom.elements[id].text)
	assert.Equal(t, "30.00px", dom.elements[id].style["top"])
	assert.Equal(t, 2, dom.ops, "the text and the top, nothing else")
}

func TestMirror_PlacesTextWhereItIsDrawn(t *testing.T) {
	dom := newFakeDOM()
	m := newMirror(dom)
	o := &object{"Centred"}
	n := MirrorNode{
		Key: o, Role: "text", Label: "Centred", Width: 200, Height: 60,
		Text: MirrorText{X: 60, Y: 10, Width: 120, FontSize: 28, LineHeight: 40, Align: "center"},
	}
	m.update([]MirrorNode{n}, 2)
	style := dom.elements[dom.order[0]].style

	assert.Equal(t, map[string]string{
		"width": "100.00px", "height": "30.00px",
		"paddingLeft": "20.00px", "paddingTop": "5.00px",
		"fontSize": "14.00px", "lineHeight": "20.00px", "textAlign": "center",
	}, style, "centred on the drawn text at 60px")

	n.Text.Align = "end"
	m.update([]MirrorNode{n}, 2)

	assert.Equal(t, "0.00px", style["paddingLeft"])
	assert.Equal(t, "10.00px", style["paddingRight"], "ending where the drawn text ends")

	n.Text.Align = "start"
	m.update([]MirrorNode{n}, 2)

	assert.Equal(t, "30.00px", style["paddingLeft"])
	assert.Equal(t, "0.00px", style["paddingRight"])

	n.Text = MirrorText{}
	m.update([]MirrorNode{n}, 2)

	assert.Equal(t, map[string]string{
		"width": "100.00px", "height": "30.00px",
		"paddingLeft": "0.00px", "paddingTop": "0.00px", "paddingRight": "0.00px",
	}, style, "no text leaves the root's font and line height")
}

func TestMirror_MovingWritesOnlyWhatChanged(t *testing.T) {
	dom := newFakeDOM()
	m := newMirror(dom)
	o := &object{"x"}
	n := MirrorNode{
		Key: o, Role: "text", Label: "x", Width: 100, Height: 20,
		Text: MirrorText{X: 4, Width: 90, FontSize: 14, LineHeight: 20, Align: "start"},
	}
	m.update([]MirrorNode{n}, 1)
	dom.ops = 0

	n.Y = 40
	m.update([]MirrorNode{n}, 1)

	assert.Equal(t, 1, dom.ops, "a scroll writes only top")
	assert.Equal(t, "40.00px", dom.elements[dom.order[0]].style["top"])
}

func TestMirror_ObjectsAtTheSamePositionGetAnElementEach(t *testing.T) {
	dom := newFakeDOM()
	m := newMirror(dom)
	a, b := &object{"a"}, &object{"b"}
	m.update([]MirrorNode{node(a, "button"), node(b, "button")}, 1)

	assert.Equal(t, []string{"a", "b"}, dom.texts())
	key, _ := m.key(dom.order[0])
	assert.Same(t, a, key)
	key, _ = m.key(dom.order[1])
	assert.Same(t, b, key)
}

func TestMirror_RoleChangeSetsOnlyTheRole(t *testing.T) {
	dom := newFakeDOM()
	m := newMirror(dom)
	o := &object{"x"}
	m.update([]MirrorNode{node(o, "text")}, 1)
	dom.ops = 0

	m.update([]MirrorNode{node(o, "link")}, 1)

	assert.Equal(t, "link", dom.elements[dom.order[0]].role)
	assert.Equal(t, 1, dom.ops)
}

func TestMirror_SameObjectTwiceGetsOneElement(t *testing.T) {
	dom := newFakeDOM()
	m := newMirror(dom)
	a, b := &object{"a"}, &object{"b"}
	m.update([]MirrorNode{node(a, "text"), node(b, "text"), node(a, "text")}, 1)

	assert.Len(t, dom.order, 2)
	assert.ElementsMatch(t, []string{"a", "b"}, dom.texts())
}

func TestMirror_EmptyFrameRemovesEverything(t *testing.T) {
	dom := newFakeDOM()
	m := newMirror(dom)
	a := &object{"a"}
	m.update([]MirrorNode{node(a, "button")}, 1)

	m.update(nil, 1)

	assert.Empty(t, dom.order)
	assert.Empty(t, dom.elements)
	assert.Nil(t, m.first)
	assert.Nil(t, m.last)
}

// countDOM only counts, so benchmarks measure the diff and the calls it makes.
type countDOM struct{ ops int }

func (d *countDOM) create(int)                   { d.ops++ }
func (d *countDOM) remove(int)                   { d.ops++ }
func (d *countDOM) insertBefore(int, int)        { d.ops++ }
func (d *countDOM) setRole(int, string)          { d.ops++ }
func (d *countDOM) setText(int, string)          { d.ops++ }
func (d *countDOM) setStyle(int, string, string) { d.ops++ }
func (d *countDOM) setFocusable(int, bool)       { d.ops++ }
func (d *countDOM) setDisabled(int, bool)        { d.ops++ }

func benchmarkNodes(n int) []MirrorNode {
	nodes := make([]MirrorNode, n)
	for i := range nodes {
		nodes[i] = MirrorNode{Key: &object{fmt.Sprint(i)}, Role: "text", Label: fmt.Sprint(i), Y: float32(i * 20), Width: 100, Height: 20}
	}
	return nodes
}

func BenchmarkMirror_Unchanged2000(b *testing.B) {
	dom := &countDOM{}
	m := newMirror(dom)
	nodes := benchmarkNodes(2000)
	m.update(nodes, 1)
	dom.ops = 0
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		m.update(nodes, 1)
	}
	b.ReportMetric(float64(dom.ops)/float64(b.N), "writes/op")
}

// BenchmarkMirror_Scrolled2000 moves every element, as a scroll does.
func BenchmarkMirror_Scrolled2000(b *testing.B) {
	dom := &countDOM{}
	m := newMirror(dom)
	nodes := benchmarkNodes(2000)
	m.update(nodes, 1)
	dom.ops = 0
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		for j := range nodes {
			nodes[j].Y++
		}
		m.update(nodes, 1)
	}
	b.ReportMetric(float64(dom.ops)/float64(b.N), "writes/op")
}
