//go:build wasm || test_web_driver

package cache

import "fyne.io/fyne/v2/internal/painter/gl/webgl"

// TextureType represents an uploaded GL texture
type TextureType = webgl.Texture

var NoTexture = webgl.NoTexture

type textureInfo struct {
	textureCacheBase

	texture  TextureType
	textFree func()
}

// IsValid will return true if the passed texture is potentially a texture
func IsValid(texture TextureType) bool {
	return webgl.Texture(texture).IsValid()
}
