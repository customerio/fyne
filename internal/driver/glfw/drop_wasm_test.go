//go:build wasm

package glfw

import (
	"syscall/js"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestHoldDroppedKeepsNamesAndOrder(t *testing.T) {
	file := func(name string) js.Value {
		return js.Global().Get("File").New([]any{"x"}, name)
	}
	files := js.Global().Get("Array").New(file("b.txt"), file("a.txt"))

	uris := holdDropped(files)()

	require.Len(t, uris, 2)
	assert.Equal(t, "b.txt", uris[0].Name())
	assert.Equal(t, "a.txt", uris[1].Name())
	assert.NotEqual(t, uris[0].String(), uris[1].String())
}
