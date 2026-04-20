package theme

import (
	"crypto/sha1"
	"encoding/binary"
	"path/filepath"
	"strings"

	"github.com/charmbracelet/lipgloss"
)

type Theme struct {
	palette   []string
	overrides map[string]string
	glowColor string
}

func New(palette []string, overrides map[string]string, glow string) *Theme {
	if len(palette) == 0 {
		palette = []string{"#7F7F7F"}
	}
	if overrides == nil {
		overrides = map[string]string{}
	}
	if glow == "" {
		glow = "#FFFF00"
	}
	return &Theme{palette: palette, overrides: overrides, glowColor: glow}
}

func (t *Theme) ProjectColor(path string) lipgloss.Color {
	abs, _ := filepath.Abs(path)
	if c, ok := t.overrides[abs]; ok {
		return lipgloss.Color(c)
	}
	if c, ok := t.overrides[path]; ok {
		return lipgloss.Color(c)
	}
	h := sha1.Sum([]byte(abs))
	idx := int(binary.BigEndian.Uint32(h[:4])) % len(t.palette)
	if idx < 0 {
		idx = -idx
	}
	return lipgloss.Color(t.palette[idx])
}

func (t *Theme) GlowColor() lipgloss.Color { return lipgloss.Color(t.glowColor) }

func ProjectLabel(path string) string {
	abs, err := filepath.Abs(path)
	if err != nil {
		abs = path
	}
	abs = strings.TrimRight(abs, "/")
	return filepath.Base(abs)
}
