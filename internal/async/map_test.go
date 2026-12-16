package async_test

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"fyne.io/fyne/v2/internal/async"
)

func TestMap_LoadAndStore(t *testing.T) {
	m1 := async.Map[string, int]{}

	m1.Store("1", 1)
	assert.Equal(t, 1, m1.Len())

	num, ok := m1.Load("1")
	assert.Equal(t, 1, num)
	assert.True(t, ok)

	num, ok = m1.Load("2")
	assert.Equal(t, 0, num)
	assert.False(t, ok)

	m2 := async.Map[int, *string]{}

	str := "example"
	m2.Store(0, &str)
	assert.Equal(t, 1, m2.Len())

	strptr, ok := m2.Load(0)
	assert.Equal(t, str, *strptr)
	assert.True(t, ok)

	m2.Store(1, nil)
	assert.Equal(t, 2, m2.Len())

	strptr, ok = m2.Load(1)
	assert.True(t, strptr == nil)
	assert.True(t, ok)

	strptr, ok = m2.Load(3)
	assert.True(t, strptr == nil)
	assert.False(t, ok)
}

func TestMap_ClearAndDelete(t *testing.T) {
	m := async.Map[int, *string]{}

	str := "example"
	m.Store(10, &str)
	assert.Equal(t, 1, m.Len())

	m.Store(11, nil)
	assert.Equal(t, 2, m.Len())

	sum := 0
	m.Range(func(key int, _ *string) bool {
		sum += key
		return true
	})
	assert.Equal(t, 21, sum)

	m.Delete(10)
	assert.Equal(t, 1, m.Len())
}

func TestMap_CombinedLoad(t *testing.T) {
	m := async.Map[int, *string]{}

	str := "1"
	actual, ok := m.LoadOrStore(1, &str)
	assert.Equal(t, &str, actual)
	assert.False(t, ok)

	actual, ok = m.LoadOrStore(1, nil)
	assert.Equal(t, &str, actual)
	assert.True(t, ok)

	m.Store(1, nil)
	actual, ok = m.LoadOrStore(1, nil)
	assert.True(t, actual == nil)
	assert.True(t, ok)

	actual, ok = m.LoadOrStore(2, nil)
	assert.True(t, actual == nil)
	assert.False(t, ok)

	actual, ok = m.LoadAndDelete(1)
	assert.True(t, actual == nil)
	assert.True(t, ok)

	actual, ok = m.LoadAndDelete(1)
	assert.True(t, actual == nil)
	assert.False(t, ok)

	m.Store(1, &str)
	actual, ok = m.LoadAndDelete(1)
	assert.Equal(t, &str, actual)
	assert.True(t, ok)
}

func TestMap_NilKeyIgnored(t *testing.T) {
	m := async.Map[any, int]{}
	key := &struct{ n int }{}
	m.Store(key, 1)

	var nilKey any
	m.Store(nilKey, 2)
	assert.Equal(t, 1, m.Len())

	num, ok := m.Load(nilKey)
	assert.Equal(t, 0, num)
	assert.False(t, ok)

	actual, loaded := m.LoadOrStore(nilKey, 3)
	assert.Equal(t, 3, actual)
	assert.False(t, loaded)
	assert.Equal(t, 1, m.Len())

	num, ok = m.LoadAndDelete(nilKey)
	assert.Equal(t, 0, num)
	assert.False(t, ok)

	m.Delete(nilKey)
	num, ok = m.Load(key)
	assert.Equal(t, 1, num)
	assert.True(t, ok)
}

// TestMap_NilKeyInALargeMap holds more than 896 entries because that is where
// js/wasm crashed on a nil key, so run it under js/wasm too.
func TestMap_NilKeyInALargeMap(t *testing.T) {
	m := async.Map[any, int]{}
	for i := 0; i < 1000; i++ {
		m.Store(&struct{ n int }{i}, i)
	}

	var nilKey any
	_, ok := m.Load(nilKey)
	assert.False(t, ok)
	m.Store(nilKey, 1)
	_, loaded := m.LoadOrStore(nilKey, 1)
	assert.False(t, loaded)
	_, ok = m.LoadAndDelete(nilKey)
	assert.False(t, ok)
	m.Delete(nilKey)
	assert.Equal(t, 1000, m.Len())
}

func TestMap_NilPointerKeyKept(t *testing.T) {
	m := async.Map[*int, int]{}
	m.Store(nil, 1)

	num, ok := m.Load(nil)
	assert.Equal(t, 1, num)
	assert.True(t, ok)
}
