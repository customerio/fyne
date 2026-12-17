package glfw

import (
	"testing"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/storage"

	"github.com/stretchr/testify/assert"
)

func TestDropFilesHoldsThemOnlyWhenSomethingTakesThem(t *testing.T) {
	held := 0
	hold := func() []fyne.URI {
		held++
		return []fyne.URI{storage.NewFileURI("/a.png")}
	}
	pos := func() fyne.Position { return fyne.NewPos(3, 4) }

	assert.False(t, dropFiles(1, nil, hold, pos), "no handler, so a paste falls through to text")
	assert.False(t, dropFiles(0, func(fyne.Position, []fyne.URI) { t.Fatal("no files to drop") }, hold, pos))
	assert.Zero(t, held)

	var gotPos fyne.Position
	var gotURIs []fyne.URI
	assert.True(t, dropFiles(1, func(p fyne.Position, uris []fyne.URI) { gotPos, gotURIs = p, uris }, hold, pos))
	assert.Equal(t, 1, held)
	assert.Equal(t, fyne.NewPos(3, 4), gotPos)
	assert.Equal(t, "a.png", gotURIs[0].Name())
}
