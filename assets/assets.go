// Package assets provides the local resources embedded in KogyokuBox.
package assets

import (
	"embed"
	"io/fs"
)

//go:embed data heroes portraits equipment
var files embed.FS

func ReadFile(name string) ([]byte, error) {
	return files.ReadFile(name)
}

func Exists(name string) bool {
	_, err := fs.Stat(files, name)
	return err == nil
}

func ReadDir(name string) ([]fs.DirEntry, error) {
	return fs.ReadDir(files, name)
}
