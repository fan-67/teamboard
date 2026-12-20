package web

import (
	"embed"
	"io/fs"
)

//go:embed all:dist
var rawDist embed.FS

// Dist returns the embedded frontend build filesystem rooted at dist/.
func Dist() (fs.FS, error) {
	return fs.Sub(rawDist, "dist")
}
