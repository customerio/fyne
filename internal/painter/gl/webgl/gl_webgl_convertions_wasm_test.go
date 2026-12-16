//go:build js && wasm

package webgl

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestSliceToTypedArray(t *testing.T) {
	small := SliceToTypedArray([]float32{1.5, -2})
	assert.Equal(t, "Float32Array", small.Get("constructor").Get("name").String())
	assert.Equal(t, 2, small.Length())
	assert.Equal(t, 1.5, small.Index(0).Float())
	assert.Equal(t, -2.0, small.Index(1).Float())

	bytes := SliceToTypedArray([]uint8{7, 8, 9})
	assert.True(t, bytes.Get("buffer").Equal(small.Get("buffer")), "uploads share one buffer")
	assert.Equal(t, 3, bytes.Length())
	assert.Equal(t, 9, bytes.Index(2).Int())

	large := make([]uint16, 1000)
	large[999] = 42
	grown := SliceToTypedArray(large)
	assert.Equal(t, 1000, grown.Length())
	assert.Equal(t, 42, grown.Index(999).Int())
	again := SliceToTypedArray([]int32{-1})
	assert.True(t, again.Get("buffer").Equal(grown.Get("buffer")), "a grown buffer is kept")
	assert.Equal(t, -1, again.Index(0).Int())

	assert.Equal(t, 0, SliceToTypedArray([]float32{}).Length())
	assert.True(t, SliceToTypedArray(nil).IsNull())
}
