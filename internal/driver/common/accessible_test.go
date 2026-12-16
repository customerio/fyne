package common_test

import (
	"testing"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/internal/driver"
	"fyne.io/fyne/v2/internal/driver/common"
	"fyne.io/fyne/v2/test"
	"fyne.io/fyne/v2/widget"

	"github.com/stretchr/testify/assert"
)

func TestTextOf_CentredLabel(t *testing.T) {
	test.NewTempApp(t)
	label := widget.NewLabel("Centred")
	label.Alignment = fyne.TextAlignCenter
	label.Resize(fyne.NewSize(300, 40))

	text, ok := common.TextOf(label)

	assert.True(t, ok)
	assert.Equal(t, "Centred", text.Text.Text)
	assert.Equal(t, fyne.TextAlignCenter, text.Text.Alignment)
	assert.Positive(t, text.Position.X, "inset by the label's padding")
	assert.Equal(t, text.Text.Size().Height, text.LineHeight)
	assert.InDelta(t, 150, text.Middle().X, 0.5)
}

func TestTextOf_MultiLineLabelHasTheDistanceBetweenLines(t *testing.T) {
	test.NewTempApp(t)
	label := widget.NewLabel("one\ntwo")
	label.Resize(label.MinSize())

	text, ok := common.TextOf(label)

	assert.True(t, ok)
	assert.Equal(t, "one", text.Text.Text)
	assert.GreaterOrEqual(t, text.LineHeight, text.Text.Size().Height)
}

func TestTextOf_NothingForAnIconButton(t *testing.T) {
	test.NewTempApp(t)
	button := widget.NewButtonWithIcon("", test.Theme().Icon("search"), nil)
	button.Resize(fyne.NewSize(40, 40))

	_, ok := common.TextOf(button)

	assert.False(t, ok)
}

func TestTextOf_MiddleTapsAStretchedHyperlink(t *testing.T) {
	test.NewTempApp(t)
	for _, align := range []fyne.TextAlign{fyne.TextAlignLeading, fyne.TextAlignCenter, fyne.TextAlignTrailing} {
		tapped := false
		link := widget.NewHyperlink("Docs", nil)
		link.Alignment = align
		link.OnTapped = func() { tapped = true }
		w := test.NewWindow(link)
		w.Resize(fyne.NewSize(400, 120))

		link.Tapped(&fyne.PointEvent{Position: fyne.NewPos(200, 60)})
		assert.False(t, tapped, "the centre of a stretched link is off its text, align %v", align)

		text, ok := common.TextOf(link)
		assert.True(t, ok)
		link.Tapped(&fyne.PointEvent{Position: text.Middle()})
		assert.True(t, tapped, "align %v", align)
		w.Close()
	}
}

// BenchmarkTextOf_DeepTree finds the text of every accessible object in 100
// nested VBoxes, as the mirror does on each repaint.
func BenchmarkTextOf_DeepTree(b *testing.B) {
	test.NewTempApp(b)
	var root fyne.CanvasObject = widget.NewLabel("leaf")
	for i := 0; i < 100; i++ {
		root = container.NewVBox(widget.NewLabel("a"), widget.NewLabel("b"), widget.NewButton("c", nil), root, widget.NewLabel("d"))
	}
	w := test.NewWindow(root)
	defer w.Close()
	w.Resize(fyne.NewSize(400, 80000))
	var objects []fyne.CanvasObject
	driver.WalkAccessible(root, func(n driver.AccessibleNode) { objects = append(objects, n.Object) })
	b.ReportMetric(float64(len(objects)), "nodes")
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		for _, o := range objects {
			common.TextOf(o)
		}
	}
}
