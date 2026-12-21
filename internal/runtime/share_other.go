//go:build !darwin && !linux

package runtime

// ShareFolder is a no-op where Unix groups don't share server folders.
func ShareFolder(string) {}

// CheckSharedFolder is a no-op where Unix groups don't share server folders.
func CheckSharedFolder(string) error { return nil }
