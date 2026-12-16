package driver_test

import (
	"testing"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/internal/driver"
	"fyne.io/fyne/v2/test"
	"fyne.io/fyne/v2/widget"

	"github.com/stretchr/testify/assert"
)

func accessibleLabels(obj fyne.CanvasObject) (labels []string, nodes []driver.AccessibleNode) {
	driver.WalkAccessible(obj, func(n driver.AccessibleNode) {
		labels = append(labels, n.Label)
		nodes = append(nodes, n)
	})
	return labels, nodes
}

func TestWalkAccessible_VisitsAccessibleObjectsThroughContainersInOrder(t *testing.T) {
	test.NewTempApp(t)
	save := widget.NewButton("Save", nil)
	hello := widget.NewLabel("Hello")
	hidden := widget.NewLabel("Hidden")
	hidden.Hide()
	content := container.NewWithoutLayout(
		container.NewWithoutLayout(hello, hidden),
		save,
		widget.NewHyperlink("Docs", nil),
	)
	content.Resize(fyne.NewSize(200, 200))
	content.Objects[0].Move(fyne.NewPos(10, 20))
	content.Objects[0].Resize(fyne.NewSize(100, 50))
	hello.Move(fyne.NewPos(5, 5))
	hello.Resize(fyne.NewSize(50, 20))
	save.Move(fyne.NewPos(0, 100))
	save.Resize(fyne.NewSize(80, 30))
	content.Objects[2].Resize(fyne.NewSize(40, 20))

	labels, nodes := accessibleLabels(content)

	assert.Equal(t, []string{"Hello", "Save", "Docs"}, labels)
	assert.Equal(t, fyne.AccessibleRoleText, nodes[0].Role)
	assert.Equal(t, fyne.NewPos(15, 25), nodes[0].Position, "absolute, through the inner container")
	assert.Equal(t, fyne.NewSize(50, 20), nodes[0].Size)
	assert.Same(t, save, nodes[1].Object)
	assert.Equal(t, fyne.AccessibleRoleButton, nodes[1].Role)
	assert.Equal(t, fyne.AccessibleRoleLink, nodes[2].Role)
}

// holder is a widget that isn't accessible, drawing a label.
type holder struct {
	widget.BaseWidget
	label *widget.Label
}

func (h *holder) CreateRenderer() fyne.WidgetRenderer {
	return widget.NewSimpleRenderer(container.NewStack(h.label))
}

// named is an accessible widget whose label names what it draws.
type named struct{ holder }

func (*named) AccessibilityLabel() string             { return "Named" }
func (*named) AccessibilityRole() fyne.AccessibleRole { return fyne.AccessibleRoleButton }

func TestWalkAccessible_PassesThroughWidgetsThatAreNotAccessible(t *testing.T) {
	test.NewTempApp(t)
	h := &holder{label: widget.NewLabel("Inside")}
	h.ExtendBaseWidget(h)
	h.Resize(fyne.NewSize(100, 20))

	labels, _ := accessibleLabels(h)

	assert.Equal(t, []string{"Inside"}, labels)
}

func TestWalkAccessible_DoesNotEnterAnAccessibleObject(t *testing.T) {
	test.NewTempApp(t)
	n := &named{holder{label: widget.NewLabel("Inside")}}
	n.ExtendBaseWidget(n)
	n.Resize(fyne.NewSize(100, 20))

	labels, _ := accessibleLabels(n)

	assert.Equal(t, []string{"Named"}, labels)
}

func TestWalkAccessible_CutsToScrolledViewAndLeavesOutWhatIsScrolledAway(t *testing.T) {
	test.NewTempApp(t)
	var rows []fyne.CanvasObject
	for _, text := range []string{"one", "two", "three", "four"} {
		l := widget.NewLabel(text)
		l.Resize(fyne.NewSize(100, 40))
		rows = append(rows, l)
	}
	for i, r := range rows {
		r.Move(fyne.NewPos(0, float32(i*40)))
	}
	inner := container.NewGridWrap(fyne.NewSize(100, 160), container.NewWithoutLayout(rows...))
	scroll := container.NewVScroll(inner)
	scroll.Resize(fyne.NewSize(100, 60))
	scroll.Offset = fyne.NewPos(0, 30)
	scroll.Refresh()

	labels, nodes := accessibleLabels(scroll)

	assert.Equal(t, []string{"one", "two", "three"}, labels, "four is scrolled away")
	assert.Equal(t, fyne.NewPos(0, 0), nodes[0].Position)
	assert.Equal(t, fyne.NewSize(100, 10), nodes[0].Size, "cut to the scrolled view")
	assert.Equal(t, fyne.NewPos(0, 10), nodes[1].Position)
	assert.Equal(t, fyne.NewSize(100, 40), nodes[1].Size)
	assert.Equal(t, fyne.NewPos(0, 50), nodes[2].Position)
	assert.Equal(t, fyne.NewSize(100, 10), nodes[2].Size)
}

// BenchmarkWalkAccessible_DeepTree walks 100 nested VBoxes with three labels
// and a button at each level, as F2's caret benchmark does.
func BenchmarkWalkAccessible_DeepTree(b *testing.B) {
	test.NewTempApp(b)
	var root fyne.CanvasObject = widget.NewLabel("leaf")
	for i := 0; i < 100; i++ {
		root = container.NewVBox(widget.NewLabel("a"), widget.NewLabel("b"), widget.NewButton("c", nil), root, widget.NewLabel("d"))
	}
	w := test.NewWindow(root)
	defer w.Close()
	w.Resize(fyne.NewSize(400, 80000))
	count := 0
	driver.WalkAccessible(root, func(driver.AccessibleNode) { count++ })
	b.ReportMetric(float64(count), "nodes")
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		driver.WalkAccessible(root, func(driver.AccessibleNode) {})
	}
}
