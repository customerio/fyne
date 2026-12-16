package goos

import "strings"

// IsMacPlatform reports whether a browser's platform names macOS, preferring
// navigator.userAgentData.platform because navigator.platform is deprecated
// and may be frozen.
func IsMacPlatform(userAgentDataPlatform, platform string) bool {
	if userAgentDataPlatform != "" {
		return userAgentDataPlatform == "macOS"
	}
	return strings.HasPrefix(platform, "Mac")
}
