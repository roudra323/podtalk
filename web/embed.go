// Package web embeds the built React UI into the podtalk binary.
package web

import (
	"embed"
	"errors"
	"fmt"
	"io/fs"
)

// The pattern matches dist-placeholder, which is committed, and dist, which
// exists only after "make web". The Go code therefore builds with or without
// Node.js installed.
//
//go:embed all:dist*
var files embed.FS

// Files returns the built UI, or a placeholder page when the UI was not built.
func Files() (fs.FS, error) {
	return pickUI(files)
}

func pickUI(all fs.FS) (fs.FS, error) {
	dir := "dist"
	_, err := fs.Stat(all, "dist/index.html")
	if errors.Is(err, fs.ErrNotExist) {
		dir = "dist-placeholder"
	} else if err != nil {
		return nil, fmt.Errorf("look for the built web UI: %w", err)
	}

	ui, err := fs.Sub(all, dir)
	if err != nil {
		return nil, fmt.Errorf("open embedded %s: %w", dir, err)
	}
	return ui, nil
}
