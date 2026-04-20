package config

import (
	"os"
	"path/filepath"

	"github.com/BurntSushi/toml"
)

type Keybinds struct {
	Leader      string `toml:"leader"`
	NewTab      string `toml:"new_tab"`
	VSplit      string `toml:"vsplit"`
	HSplit      string `toml:"hsplit"`
	Zoom        string `toml:"zoom"`
	Close       string `toml:"close"`
	NextTab     string `toml:"next_tab"`
	PrevTab     string `toml:"prev_tab"`
	NextPane    string `toml:"next_pane"`
	Layout      string `toml:"layout"`
	MouseToggle string `toml:"mouse_toggle"`
	Quit        string `toml:"quit"`
}

type Config struct {
	Shell         string            `toml:"shell"`
	Palette       []string          `toml:"palette"`
	ProjectColors map[string]string `toml:"project_colors"`
	GlowColor     string            `toml:"glow_color"`
	Keybinds      Keybinds          `toml:"keybinds"`
}

func Default() Config {
	return Config{
		Shell: os.Getenv("SHELL"),
		Palette: []string{
			"#FF6B6B", "#4ECDC4", "#45B7D1", "#FFA07A",
			"#98D8C8", "#F7DC6F", "#BB8FCE", "#85C1E2",
			"#F1948A", "#82E0AA", "#F8B739", "#A569BD",
		},
		ProjectColors: map[string]string{},
		GlowColor:     "#FFFF00",
		Keybinds: Keybinds{
			Leader:      "ctrl+a",
			NewTab:      "t",
			VSplit:      "v",
			HSplit:      "s",
			Zoom:        "z",
			Close:       "w",
			NextTab:     "n",
			PrevTab:     "p",
			NextPane:    "o",
			Layout:      "g",
			MouseToggle: "m",
			Quit:        "q",
		},
	}
}

func Load() Config {
	c := Default()
	home, err := os.UserHomeDir()
	if err == nil {
		path := filepath.Join(home, ".config", "claudx", "config.toml")
		if _, err := os.Stat(path); err == nil {
			_, _ = toml.DecodeFile(path, &c)
		}
	}
	if c.Shell == "" {
		c.Shell = "/bin/zsh"
	}
	return c
}
