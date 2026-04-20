package project

import (
	"os"
	"path/filepath"
)

var markers = []string{".git", "go.mod", "package.json", "Cargo.toml", "pyproject.toml", ".hg"}

// Root walks up from `path` looking for a directory containing one of the
// known project-root markers. If none is found, `path` itself is returned.
// This keeps labels/colors stable while navigating inside a project.
func Root(path string) string {
	if path == "" {
		return path
	}
	p := path
	for {
		for _, m := range markers {
			if _, err := os.Stat(filepath.Join(p, m)); err == nil {
				return p
			}
		}
		parent := filepath.Dir(p)
		if parent == p || parent == "" {
			return path
		}
		p = parent
	}
}

// Label returns the basename of a project root, with a reasonable fallback
// for filesystem edge cases like "/".
func Label(path string) string {
	if path == "" || path == "/" {
		return "/"
	}
	return filepath.Base(path)
}
