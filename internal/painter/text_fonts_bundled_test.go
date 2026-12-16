//go:build !no_default_text_fonts

package painter_test

// textFontsBundled says whether NotoSans is in the build, so tests that pin its metrics can skip when it is not.
const textFontsBundled = true
