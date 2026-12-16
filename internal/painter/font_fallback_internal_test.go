package painter

import (
	"testing"

	"github.com/go-text/typesetting/fontscan"
	"github.com/stretchr/testify/assert"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/theme"
)

func TestLookupFacesLeavesOutAFontThatDoesNotParse(t *testing.T) {
	broken := &fyne.StaticResource{StaticName: "broken.ttf", StaticContent: []byte("not a font")}
	faces := lookupFaces(theme.DefaultTextMonospaceFont(), broken, []fyne.Resource{broken}, fontscan.SansSerif, fyne.TextStyle{})

	assert.Same(t, loadMeasureFont(theme.DefaultTextMonospaceFont()).Font, faces.faces[0].Font)
	for _, face := range faces.faces {
		assert.NotNil(t, face)
	}
	assert.Equal(t, len(faces.faces), faces.fixed)
}
