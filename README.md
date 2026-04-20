# claudx

A minimal terminal multiplexer built specifically for running **multiple Claude Code sessions in parallel**, one per project, without losing track of which pane belongs to which project.

## Why

When you run several Claude Code sessions at once — each in its own folder — they start looking identical. You miss which one needs input, you type into the wrong one, you fumble between terminal tabs.

`claudx` solves that by making **project identity impossible to miss**:

- Every pane border is colored by its project folder (stable hash → same project, same color every time).
- Every pane carries the project's **folder name as a visible label**.
- When a Claude session finishes or needs input, its pane border **glows**, and the tab gets a `●` — you always know where to look.
- The tab bar stays out of the way but mirrors the project colors.

It's a tiny tool (~1000 lines of Go) with one job: let you work N projects in parallel without guessing.

## Requirements

- macOS (tested on Apple Silicon, macOS 14+)
- Go 1.22+ to build
- A terminal that supports 256 colors (Terminal.app, iTerm2, Ghostty, Kitty, Alacritty — all fine)

## Install

```sh
git clone <your-fork-url> claudx
cd claudx
go build -o ~/.local/bin/claudx ./cmd/claudx
```

Make sure `~/.local/bin` is on your `PATH`.

## Usage

```sh
claudx            # launch in current folder
claudx <path>     # launch rooted at another folder
claudx help       # key reference
```

Inside, all commands use a **leader key** (default `Ctrl+A`, tmux-style). The status bar at the bottom always shows what's available.

### Keybinds

| Press | Action |
|-------|--------|
| `Ctrl+A`, `t` | Open a new tab in the current pane's cwd |
| `Ctrl+A`, `v` / `s` | Split: add a pane to the current tab |
| `Ctrl+A`, `z` | Zoom/unzoom the focused pane (full-tab view) |
| `Ctrl+A`, `g` | Cycle layout (columns ⇄ grid) |
| `Ctrl+A`, `w` | Close the focused pane |
| `Ctrl+A`, `n` / `p` | Next / previous tab |
| `Ctrl+A`, `←` `↑` `↓` `→` | Cycle panes within the tab |
| `Ctrl+A`, `o` | Next pane (same as `→`) |
| `Ctrl+A`, `m` | Toggle mouse on/off |
| `Ctrl+A`, `q` | Quit |

### Copy / paste

By default **mouse is off**, so:

- **Drag to select** text natively.
- **`Cmd+C`** copies.
- **`Cmd+V`** pastes into whichever pane is focused.

Turn mouse on with `Ctrl+A m` if you want to click tabs or panes. When mouse is on, **hold `⌥` (Option) while dragging** to reclaim native selection.

### Attention glow for Claude Code

When a Claude session emits a `Stop` or `Notification` event, the pane's border flips to yellow (double-line) and the tab label gets a `●`. Focusing the pane clears it.

Wire the hooks by adding these to `~/.claude/settings.json`:

```json
{
  "hooks": {
    "Stop": [
      {
        "matcher": "",
        "hooks": [
          { "type": "command", "command": "$HOME/.local/bin/claudx notify stop 2>/dev/null" }
        ]
      }
    ],
    "Notification": [
      {
        "matcher": "",
        "hooks": [
          { "type": "command", "command": "$HOME/.local/bin/claudx notify notification 2>/dev/null" }
        ]
      }
    ]
  }
}
```

Each shell spawned by claudx carries a `CLAUDX_PANE_ID` env var that the `claudx notify` helper uses to route the event to the right pane via a unix socket at `~/.claudx/sock`. When claudx isn't running, the notify call is a harmless no-op.

## Configuration

If `~/.config/claudx/config.toml` exists, it's loaded. All keys are optional; unspecified keys fall back to defaults.

```toml
shell      = "/bin/zsh"
glow_color = "#FFFF00"

# Palette used to color projects (deterministically hashed from abs path).
palette = [
  "#FF6B6B", "#4ECDC4", "#45B7D1", "#FFA07A",
  "#98D8C8", "#F7DC6F", "#BB8FCE", "#85C1E2",
  "#F1948A", "#82E0AA", "#F8B739", "#A569BD",
]

# Pin specific folders to specific colors.
[project_colors]
"/Users/me/dev/booksic"  = "#FF6B6B"
"/Users/me/dev/pixalia"  = "#4ECDC4"

[keybinds]
leader       = "ctrl+a"
new_tab      = "t"
vsplit       = "v"
hsplit       = "s"
zoom         = "z"
layout       = "g"
close        = "w"
next_tab     = "n"
prev_tab     = "p"
next_pane    = "o"
mouse_toggle = "m"
quit         = "q"
```

## Architecture

- `cmd/claudx` — entry point, `notify` subcommand
- `internal/pane` — PTY + vt10x virtual terminal, color-preserving render
- `internal/tab` — tab with N panes, columns/grid tiling, zoom
- `internal/theme` — stable per-project color assignment from path hash
- `internal/project` — project root detection (`.git`, `go.mod`, `package.json`, …)
- `internal/hook` — unix-socket listener for Claude Code Stop/Notification hooks
- `internal/config` — TOML config loader
- `internal/app` — Bubble Tea root model, leader dispatcher, tab bar

Built on [Bubble Tea](https://github.com/charmbracelet/bubbletea), [Lipgloss](https://github.com/charmbracelet/lipgloss), [creack/pty](https://github.com/creack/pty), and [hinshun/vt10x](https://github.com/hinshun/vt10x).

## Known limits

This is a v0.1 that solves one workflow well. These are intentionally out of scope for now:

- No scrollback / copy-mode — anything above the current screen is gone.
- No directional pane navigation — arrows cycle, they don't move to the pane visually to your right.
- No session persistence across relaunches.
- No Linux / Windows support (uses `lsof` for cwd detection and macOS-friendly defaults).
- No mouse wheel scroll (disabled with mouse).

PRs that stay aligned with the "never-guess project identity" core are welcome.

## License

MIT — see [LICENSE](LICENSE).
