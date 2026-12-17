package goos

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestIsMacPlatform(t *testing.T) {
	assert.True(t, IsMacPlatform("macOS", "MacIntel"))
	assert.True(t, IsMacPlatform("", "MacIntel"), "no userAgentData, as in Safari and Firefox")
	assert.False(t, IsMacPlatform("Windows", "MacIntel"), "userAgentData wins over a frozen platform")
	assert.False(t, IsMacPlatform("", "Win32"))
	assert.False(t, IsMacPlatform("Linux", "Linux x86_64"))
	assert.False(t, IsMacPlatform("", "iPhone"))
}
