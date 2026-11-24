// Package web exposes the built frontend so the server can embed it into the binary.
package web

import (
	"embed"
	"io/fs"
)

// Built by `npm run build` in this directory; the pattern fails to compile until it exists.
//
//go:embed dist
var dist embed.FS

// Dist is the frontend build output, rooted at dist itself.
var Dist, _ = fs.Sub(dist, "dist")
