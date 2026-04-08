package httpapi

import (
	"embed"
	"io/fs"
)

//go:embed frontend/index.html frontend/styles.css frontend/src/*.js
var embeddedAssets embed.FS

func frontendFS() (fs.FS, error) {
	assets, err := fs.Sub(embeddedAssets, "frontend")
	if err != nil {
		return nil, err
	}

	return assets, nil
}
