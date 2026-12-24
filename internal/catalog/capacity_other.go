//go:build !linux

package catalog

// Local development builds serialize turns without Linux host metrics.
func capacity(folder, provider string) string { return "" }
