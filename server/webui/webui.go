// Package webui embeds the built frontend.
package webui

import (
	"embed"
	"errors"
	"io/fs"
)

//go:embed all:dist
var embedded embed.FS

// Files returns the built frontend, or an error if it was not built before the server.
func Files() (fs.FS, error) {
	files, err := fs.Sub(embedded, "dist")
	if err != nil {
		return nil, err
	}
	if _, err := fs.Stat(files, "index.html"); err != nil {
		return nil, errors.New("frontend is not built: run `npm run build` in /web, then build the server again")
	}
	return files, nil
}
