// Package web exposes the built frontend (web/dist) to the Go binary.
// Run `make web` (or `make build`) first; until then dist holds only a placeholder.
package web

import (
	"embed"
	"io/fs"
)

//go:embed all:dist
var dist embed.FS

// Dist returns the contents of web/dist rooted at "/".
func Dist() fs.FS {
	sub, err := fs.Sub(dist, "dist")
	if err != nil {
		panic(err)
	}
	return sub
}
