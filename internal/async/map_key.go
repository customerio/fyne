package async

// nilKey reports whether key is a nil interface, which Map never hands to a map
// because Go 1.26 and 1.27 crash on js/wasm when a map holding more than 896
// entries is given one (golang/go#83042).
func nilKey(key any) bool {
	return key == nil
}
