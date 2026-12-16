//go:build wasm

package browser

import (
	"strconv"
	"syscall/js"
)

const (
	mirrorIDPrefix  = "fyne-a11y-"
	mirrorDataKey   = "data-fyne-a11y"
	activeAttribute = "aria-activedescendant"
	styleProperty   = "style"
)

// MirrorNode is one accessible object in the page's hidden mirror of the
// canvas, known across frames by its Key compared with == and placed by bounds
// in framebuffer pixels.
type MirrorNode struct {
	Key                 any
	Role                string
	Label               string
	X, Y, Width, Height float32
	Focusable, Disabled bool
}

// SetMirror makes the mirror hold nodes, in order, and points the input
// textarea's aria-activedescendant at the focused node, if it is one of them.
func (w *Window) SetMirror(nodes []MirrorNode, focused any) {
	if w.mirror != nil {
		w.mirror.update(nodes, focused, float32(w.devicePixelRatio))
	}
}

// SetMirrorHandlers sets the functions that get a node's Key when an assistive
// technology focuses or clicks its mirror element.
func (w *Window) SetMirrorHandlers(focus, activate func(key any)) {
	w.mirrorFocus, w.mirrorActivate = focus, activate
}

// ariaRole maps a Fyne role to an ARIA role and gives text none, because a
// plain element's text content is what screen readers read and find matches.
func ariaRole(role string) string {
	switch role {
	case "button", "link":
		return role
	case "container":
		return "group"
	default:
		return ""
	}
}

// mirrorDOM is what the mirror does to the page, so the diff can be tested
// without one.
type mirrorDOM interface {
	create(id int)
	remove(id int)
	// insertBefore moves or adds id before the element before, or last when
	// before is 0.
	insertBefore(id, before int)
	setRole(id int, role string)
	setText(id int, text string)
	setBounds(id int, x, y, width, height float32)
	setFocusable(id int, focusable bool)
	setDisabled(id int, disabled bool)
	// setActive points aria-activedescendant at id, or removes it when id is 0.
	setActive(id int)
}

type mirrorEntry struct {
	id         int
	node       MirrorNode
	prev, next *mirrorEntry
	seen       uint64
	placed     uint64
}

// mirror keeps the page's elements in step with the accessible objects by
// diffing each frame's nodes against the last, keyed by Key, so an unchanged
// frame touches no DOM and a changed one touches only what changed.
type mirror struct {
	dom         mirrorDOM
	byKey       map[any]*mirrorEntry
	byID        map[int]*mirrorEntry
	first, last *mirrorEntry
	nextID      int
	frame       uint64
	active      int
	found       []*mirrorEntry // each frame's lookups, kept for the next
}

func newMirror(dom mirrorDOM) *mirror {
	return &mirror{dom: dom, byKey: map[any]*mirrorEntry{}, byID: map[int]*mirrorEntry{}}
}

func (m *mirror) update(nodes []MirrorNode, focused any, pixelRatio float32) {
	m.frame++
	found := m.found[:0]
	for i := range nodes {
		e := m.byKey[nodes[i].Key]
		if e != nil {
			e.seen = m.frame
		}
		found = append(found, e)
	}
	for e := m.first; e != nil; {
		next := e.next
		if e.seen != m.frame {
			m.unlink(e)
			delete(m.byKey, e.node.Key)
			delete(m.byID, e.id)
			m.dom.remove(e.id)
		}
		e = next
	}

	// Placing from the end puts each element before the one that follows it,
	// so only elements whose next sibling changed move.
	var after *mirrorEntry
	for i := len(nodes) - 1; i >= 0; i-- {
		n := scaled(nodes[i], pixelRatio)
		e := found[i]
		if e == nil {
			// new this frame, or the same new object earlier in nodes
			e = m.byKey[n.Key]
		}
		switch ok := e != nil; {
		case ok && e.placed == m.frame:
			continue // the same object twice; it stays where it was placed
		case !ok:
			m.nextID++
			e = &mirrorEntry{id: m.nextID, node: n}
			m.byKey[n.Key], m.byID[e.id] = e, e
			m.dom.create(e.id)
			m.set(e.id, MirrorNode{}, n)
			m.link(e, after)
			m.dom.insertBefore(e.id, idOf(after))
		default:
			m.set(e.id, e.node, n)
			e.node = n
			if e.next != after {
				m.unlink(e)
				m.link(e, after)
				m.dom.insertBefore(e.id, idOf(after))
			}
		}
		e.placed = m.frame
		after = e
	}
	clear(found)
	m.found = found[:0]

	// The focused key is looked up only when it isn't nil, because from Go 1.26
	// js/wasm faults on a nil interface key in a map of more than 896 entries.
	active := 0
	if focused != nil {
		if e, ok := m.byKey[focused]; ok {
			active = e.id
		}
	}
	if active != m.active {
		m.active = active
		m.dom.setActive(active)
	}
}

// key returns the Key of the node whose element has id.
func (m *mirror) key(id int) (any, bool) {
	e, ok := m.byID[id]
	if !ok {
		return nil, false
	}
	return e.node.Key, true
}

func scaled(n MirrorNode, pixelRatio float32) MirrorNode {
	if pixelRatio > 0 {
		n.X, n.Y, n.Width, n.Height = n.X/pixelRatio, n.Y/pixelRatio, n.Width/pixelRatio, n.Height/pixelRatio
	}
	return n
}

func (m *mirror) set(id int, old, n MirrorNode) {
	if role := ariaRole(n.Role); role != ariaRole(old.Role) {
		m.dom.setRole(id, role)
	}
	if n.Label != old.Label {
		m.dom.setText(id, n.Label)
	}
	if n.X != old.X || n.Y != old.Y || n.Width != old.Width || n.Height != old.Height {
		m.dom.setBounds(id, n.X, n.Y, n.Width, n.Height)
	}
	if n.Focusable != old.Focusable {
		m.dom.setFocusable(id, n.Focusable)
	}
	if n.Disabled != old.Disabled {
		m.dom.setDisabled(id, n.Disabled)
	}
}

func idOf(e *mirrorEntry) int {
	if e == nil {
		return 0
	}
	return e.id
}

func (m *mirror) unlink(e *mirrorEntry) {
	if e.prev != nil {
		e.prev.next = e.next
	} else {
		m.first = e.next
	}
	if e.next != nil {
		e.next.prev = e.prev
	} else {
		m.last = e.prev
	}
	e.prev, e.next = nil, nil
}

// link puts e before after, or last when after is nil.
func (m *mirror) link(e, after *mirrorEntry) {
	e.next = after
	if after == nil {
		e.prev = m.last
		m.last = e
	} else {
		e.prev = after.prev
		after.prev = e
	}
	if e.prev != nil {
		e.prev.next = e
	} else {
		m.first = e
	}
}

// jsMirror keeps one element per accessible object at its bounds in a layer
// over the canvas that takes no pointer events and has transparent text, so
// screen readers and find see the text and find's highlight lands on the canvas
// where the text is drawn.
type jsMirror struct {
	root     js.Value
	elements map[int]js.Value
}

func (w *Window) addMirror(newJsFuncFrom func(func(js.Value, []js.Value) any) js.Func) {
	root := document.Call("createElement", "div")
	root.Set(styleProperty, "position: fixed; left: 0; top: 0; width: 100%; height: 100%; overflow: hidden; "+
		"pointer-events: none; color: transparent; background: transparent; font-size: 14px;")
	w.app.Call("appendChild", root)
	dom := &jsMirror{root: root, elements: map[int]js.Value{}}
	w.mirror = newMirror(dom)
	w.mirrorRoot = root

	// The textarea takes the page's focus back once Fyne has acted on an
	// assistive technology's click or focus, so typing keeps reaching it.
	handle := func(ev js.Value, run func(key any)) {
		id, ok := mirrorElementID(ev.Get("target"))
		if !ok {
			return
		}
		key, ok := w.mirror.key(id)
		if !ok {
			return
		}
		w.events.push(func() {
			if run != nil {
				run(key)
			}
			FocusTextInput()
		})
	}
	listen := w.eventTarget(root)
	listen.add("click", newJsFuncFrom(func(_ js.Value, args []js.Value) any {
		args[0].Call("preventDefault")
		handle(args[0], w.mirrorActivate)
		return nil
	}))
	listen.add("focusin", newJsFuncFrom(func(_ js.Value, args []js.Value) any {
		handle(args[0], w.mirrorFocus)
		return nil
	}))
}

// inMirror reports whether an event's target is a mirror element, which only
// an assistive technology reaches because the mirror takes no pointer events.
func (w *Window) inMirror(target js.Value) bool {
	return !w.mirrorRoot.IsUndefined() && target.Type() == js.TypeObject &&
		w.mirrorRoot.Call("contains", target).Bool()
}

func mirrorElementID(target js.Value) (int, bool) {
	if target.Type() != js.TypeObject || target.Get("closest").IsUndefined() {
		return 0, false
	}
	el := target.Call("closest", "["+mirrorDataKey+"]")
	if el.IsNull() {
		return 0, false
	}
	id, err := strconv.Atoi(el.Call("getAttribute", mirrorDataKey).String())
	return id, err == nil
}

func (d *jsMirror) create(id int) {
	el := document.Call("createElement", "div")
	el.Set("id", mirrorIDPrefix+strconv.Itoa(id))
	el.Call(setAttribute, mirrorDataKey, strconv.Itoa(id))
	el.Set(styleProperty, "position: absolute; margin: 0; padding: 0; overflow: hidden; white-space: pre;")
	d.elements[id] = el
}

func (d *jsMirror) remove(id int) {
	d.elements[id].Call("remove")
	delete(d.elements, id)
}

func (d *jsMirror) insertBefore(id, before int) {
	ref := js.Null()
	if before != 0 {
		ref = d.elements[before]
	}
	d.root.Call("insertBefore", d.elements[id], ref)
}

func (d *jsMirror) setRole(id int, role string) {
	if role == "" {
		d.elements[id].Call(removeAttribute, roleAttribute)
		return
	}
	d.elements[id].Call(setAttribute, roleAttribute, role)
}

func (d *jsMirror) setText(id int, text string) {
	d.elements[id].Set("textContent", text)
}

func (d *jsMirror) setBounds(id int, x, y, width, height float32) {
	style := d.elements[id].Get(styleProperty)
	style.Set("left", px(x))
	style.Set("top", px(y))
	style.Set("width", px(width))
	style.Set("height", px(height))
	style.Set("lineHeight", px(height))
}

func (d *jsMirror) setFocusable(id int, focusable bool) {
	if focusable {
		d.elements[id].Call(setAttribute, "tabindex", "-1")
		return
	}
	d.elements[id].Call(removeAttribute, "tabindex")
}

func (d *jsMirror) setDisabled(id int, disabled bool) {
	if disabled {
		d.elements[id].Call(setAttribute, "aria-disabled", "true")
		return
	}
	d.elements[id].Call(removeAttribute, "aria-disabled")
}

func (*jsMirror) setActive(id int) {
	if textInput.IsUndefined() {
		return
	}
	if id == 0 {
		textInput.Call(removeAttribute, activeAttribute)
		return
	}
	textInput.Call(setAttribute, activeAttribute, mirrorIDPrefix+strconv.Itoa(id))
}

func px(v float32) string {
	return strconv.FormatFloat(float64(v), 'f', 2, 32) + "px"
}
