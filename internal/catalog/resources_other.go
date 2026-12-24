//go:build !linux

package catalog

func measure(v *resources) { v.OS = v.Platform }
