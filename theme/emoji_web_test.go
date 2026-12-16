//go:build wasm || test_web_driver

package theme_test

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"fyne.io/fyne/v2/theme"
)

func TestTheWebStartsWithNoEmojiFont(t *testing.T) {
	assert.Nil(t, theme.DefaultEmojiFont())
}
