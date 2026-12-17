// Package web contains the production client built by Vite.
package web

import "embed"

//go:embed dist
var Assets embed.FS
