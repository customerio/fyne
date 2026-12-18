package painter

import (
	"maps"
	"sync"
	"sync/atomic"
	"unsafe"

	"github.com/go-text/typesetting/font"
)

// releasedFontsMax bounds the releases kept for atlases to catch up on. An
// atlas further behind than this forgets all it has shaped and rasterised.
const releasedFontsMax = 1024

// releasedFont is what one ReleaseFontScope let go of, by address alone, so
// the record keeps nothing alive. An address reused after a collection only
// costs an atlas a cache miss.
type releasedFont struct {
	items []uintptr // *FontCacheItem
	faces []uintptr // *font.Face loaded for the released scope alone
}

var atlasReleases struct {
	sync.Mutex
	base  uint64 // the sequence number of fonts[0]
	fonts []releasedFont
	// count is base + len(fonts), read without the lock on every TextQuads.
	count atomic.Uint64
}

func addressOf[T any](p *T) uintptr {
	return uintptr(unsafe.Pointer(p)) //nolint:gosec // an address only, so the record keeps no font alive
}

// releaseFromAtlases tells every glyph atlas to forget items and faces,
// which a released ThemeOverride scope would otherwise keep alive in them.
func releaseFromAtlases(items []*FontCacheItem, faces []*font.Face) {
	r := releasedFont{items: make([]uintptr, len(items)), faces: make([]uintptr, len(faces))}
	for i, item := range items {
		r.items[i] = addressOf(item)
	}
	for i, face := range faces {
		r.faces[i] = addressOf(face)
	}

	atlasReleases.Lock()
	defer atlasReleases.Unlock()
	atlasReleases.fonts = append(atlasReleases.fonts, r)
	if len(atlasReleases.fonts) > releasedFontsMax {
		atlasReleases.fonts = atlasReleases.fonts[1:]
		atlasReleases.base++
	}
	atlasReleases.count.Store(atlasReleases.base + uint64(len(atlasReleases.fonts)))
}

// forgetReleasedFonts drops the shaped strings and glyphs of every font scope
// released since this atlas last looked.
func (a *GlyphAtlas) forgetReleasedFonts() {
	if a.releasedSeen == atlasReleases.count.Load() {
		return
	}

	items, faces := make(map[uintptr]bool), make(map[uintptr]bool)
	atlasReleases.Lock()
	behind := a.releasedSeen < atlasReleases.base
	if !behind {
		for _, r := range atlasReleases.fonts[a.releasedSeen-atlasReleases.base:] {
			for _, item := range r.items {
				items[item] = true
			}
			for _, face := range r.faces {
				faces[face] = true
			}
		}
	}
	a.releasedSeen = atlasReleases.base + uint64(len(atlasReleases.fonts))
	atlasReleases.Unlock()

	if behind {
		clear(a.shaped)
		clear(a.entries)
		return
	}
	maps.DeleteFunc(a.shaped, func(k shapedKey, _ shapedEntry) bool { return items[addressOf(k.face)] })
	maps.DeleteFunc(a.entries, func(k glyphKey, _ glyphEntry) bool { return faces[addressOf(k.face)] })
}
