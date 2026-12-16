package painter

import (
	"testing"

	"github.com/go-text/typesetting/fontscan"
	"github.com/stretchr/testify/assert"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/theme"
)

func TestLookupFacesWithoutAFallbackUsesTheThemeFont(t *testing.T) {
	faces := lookupFaces(theme.DefaultTextMonospaceFont(), nil, nil, fontscan.SansSerif, fyne.TextStyle{})

	assert.NotNil(t, faces.faces[0])
	assert.Equal(t, loadMeasureFont(theme.DefaultTextMonospaceFont()).Font, faces.faces[0].Font)
	for _, face := range faces.faces {
		assert.NotNil(t, face)
	}
}
