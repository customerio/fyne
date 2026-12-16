package goos

import (
	"sync"
	"syscall/js"
)

// BrowserOnMac reports whether the browser running the app runs on macOS, so
// a web build can follow the platform's conventions at run time.
var BrowserOnMac = sync.OnceValue(func() bool {
	navigator := js.Global().Get("navigator")
	if navigator.IsUndefined() {
		return false
	}
	return IsMacPlatform(stringOf(navigator.Get("userAgentData"), "platform"), stringOf(navigator, "platform"))
})

func stringOf(v js.Value, name string) string {
	if v.Type() != js.TypeObject {
		return ""
	}
	field := v.Get(name)
	if field.Type() != js.TypeString {
		return ""
	}
	return field.String()
}
