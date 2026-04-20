package main

import (
	"fmt"
	"os"
	"path/filepath"

	tea "github.com/charmbracelet/bubbletea"

	"github.com/andresomar/claudx/internal/app"
	"github.com/andresomar/claudx/internal/config"
	"github.com/andresomar/claudx/internal/hook"
)

func main() {
	args := os.Args[1:]
	if len(args) > 0 {
		switch args[0] {
		case "notify":
			runNotify(args[1:])
			return
		case "help", "-h", "--help":
			printHelp()
			return
		}
	}

	start := "."
	if len(args) > 0 {
		start = args[0]
	}
	abs, err := filepath.Abs(start)
	if err != nil {
		fmt.Fprintln(os.Stderr, "claudx: bad path:", err)
		os.Exit(1)
	}
	if st, err := os.Stat(abs); err != nil || !st.IsDir() {
		fmt.Fprintln(os.Stderr, "claudx: not a directory:", abs)
		os.Exit(1)
	}

	cfg := config.Load()
	m := app.New(cfg, abs)

	prog := tea.NewProgram(m, tea.WithAltScreen())
	m.SetProgram(prog)

	if err := hook.Listen(prog); err != nil {
		fmt.Fprintln(os.Stderr, "claudx: hook socket:", err)
	}

	if _, err := prog.Run(); err != nil {
		fmt.Fprintln(os.Stderr, "claudx:", err)
		os.Exit(1)
	}
}

func runNotify(args []string) {
	if len(args) < 1 {
		fmt.Fprintln(os.Stderr, "usage: claudx notify <kind> [pane_id]")
		os.Exit(2)
	}
	kind := args[0]
	id := os.Getenv("CLAUDX_PANE_ID")
	if len(args) >= 2 {
		id = args[1]
	}
	if id == "" {
		return
	}
	_ = hook.Notify(id, kind)
}

func printHelp() {
	fmt.Println(`claudx — multi-project terminal for Claude Code

USAGE
  claudx [PATH]              open a new TUI rooted at PATH (default: cwd)
  claudx notify <kind>       send attention event (used by Claude hooks)
  claudx help                show this help

KEYS
  Leader = ctrl+a (configurable in ~/.config/claudx/config.toml)
  Then:
    t  new tab in current pane's cwd
    v  split current tab (add pane)
    z  zoom / unzoom current pane
    g  cycle layout (columns ⇄ grid)
    w  close current pane
    n / p  next / previous tab
    o  next pane in tab
    q  quit`)
}
