package tab

import (
	"strings"

	"github.com/charmbracelet/lipgloss"

	"github.com/andresomar/claudx/internal/pane"
	"github.com/andresomar/claudx/internal/project"
	"github.com/andresomar/claudx/internal/theme"
)

type Layout int

const (
	LayoutColumns Layout = iota // all panes side-by-side as vertical strips
	LayoutGrid                  // near-square grid (rows × cols)
)

func (l Layout) Next() Layout {
	if l == LayoutColumns {
		return LayoutGrid
	}
	return LayoutColumns
}

func (l Layout) Name() string {
	if l == LayoutGrid {
		return "grid"
	}
	return "columns"
}

// SlotAt returns the index of the pane occupying the cell at (x,y) within
// the tab's WxH body area. Used for mouse-click focus.
func (t *Tab) SlotAt(w, h, x, y int) (int, bool) {
	if len(t.Panes) == 0 || x < 0 || y < 0 || x >= w || y >= h {
		return 0, false
	}
	if t.Zoomed {
		return t.Active, true
	}
	if t.Layout == LayoutGrid {
		return t.slotAtGrid(w, h, x, y)
	}
	return t.slotAtColumns(w, x)
}

func (t *Tab) slotAtColumns(w, x int) (int, bool) {
	widths := divideEven(w, len(t.Panes))
	cx := 0
	for i, pw := range widths {
		if x >= cx && x < cx+pw {
			return i, true
		}
		cx += pw
	}
	return 0, false
}

func (t *Tab) slotAtGrid(w, h, x, y int) (int, bool) {
	n := len(t.Panes)
	cols, rows := gridShape(n)
	rowHeights := divideEven(h, rows)
	idx := 0
	cy := 0
	for r := 0; r < rows; r++ {
		remaining := n - idx
		rowCols := cols
		if remaining < cols {
			rowCols = remaining
		}
		widths := divideEven(w, rowCols)
		if y >= cy && y < cy+rowHeights[r] {
			cx := 0
			for c := 0; c < rowCols; c++ {
				if x >= cx && x < cx+widths[c] {
					return idx + c, true
				}
				cx += widths[c]
			}
			return 0, false
		}
		idx += rowCols
		cy += rowHeights[r]
	}
	return 0, false
}

type Tab struct {
	Project string // absolute folder path (the dir the tab was opened for)
	Panes   []*pane.Pane
	Active  int
	Zoomed  bool
	Layout  Layout
}

func divideEven(total, n int) []int {
	if n <= 0 {
		return nil
	}
	out := make([]int, n)
	base := total / n
	rem := total - base*n
	for i := range out {
		out[i] = base
		if i < rem {
			out[i]++
		}
	}
	return out
}

// Render draws the tab. Layout either tiles horizontally (columns) or in a
// near-square grid; zoom collapses to just the active pane.
func (t *Tab) Render(w, h int, th *theme.Theme, attention map[string]bool) string {
	if len(t.Panes) == 0 || w <= 0 || h <= 0 {
		return strings.Repeat(" ", max1(w))
	}
	if t.Zoomed {
		p := t.Panes[t.Active]
		return renderPane(p, w, h, th, true, attention[p.ID])
	}
	if t.Layout == LayoutGrid {
		return t.renderGrid(w, h, th, attention)
	}
	return t.renderColumns(w, h, th, attention)
}

func (t *Tab) renderColumns(w, h int, th *theme.Theme, attention map[string]bool) string {
	widths := divideEven(w, len(t.Panes))
	parts := make([]string, len(t.Panes))
	for i, p := range t.Panes {
		parts[i] = renderPane(p, widths[i], h, th, i == t.Active, attention[p.ID])
	}
	return lipgloss.JoinHorizontal(lipgloss.Top, parts...)
}

// gridShape returns (cols, rows) for n panes arranged as a near-square grid.
// Examples: 1→(1,1) 2→(2,1) 3→(2,2) 4→(2,2) 5→(3,2) 6→(3,2) 7→(3,3) 9→(3,3).
func gridShape(n int) (cols, rows int) {
	if n <= 1 {
		return 1, 1
	}
	cols = 1
	for cols*cols < n {
		cols++
	}
	rows = (n + cols - 1) / cols
	return cols, rows
}

func (t *Tab) renderGrid(w, h int, th *theme.Theme, attention map[string]bool) string {
	n := len(t.Panes)
	cols, rows := gridShape(n)
	rowHeights := divideEven(h, rows)
	rowStrings := make([]string, rows)
	idx := 0
	for r := 0; r < rows; r++ {
		// how many panes live on this row
		remaining := n - idx
		rowCols := cols
		if remaining < cols {
			rowCols = remaining
		}
		widths := divideEven(w, rowCols)
		cells := make([]string, rowCols)
		for c := 0; c < rowCols; c++ {
			p := t.Panes[idx]
			cells[c] = renderPane(p, widths[c], rowHeights[r], th, idx == t.Active, attention[p.ID])
			idx++
		}
		rowStrings[r] = lipgloss.JoinHorizontal(lipgloss.Top, cells...)
	}
	return lipgloss.JoinVertical(lipgloss.Left, rowStrings...)
}

func renderPane(p *pane.Pane, w, h int, th *theme.Theme, focused, glow bool) string {
	innerW := max1(w - 2)
	innerH := max1(h - 3) // 2 for border, 1 for label row

	p.Resize(innerW, innerH)

	// Per-pane identity derives from its shell's CURRENT cwd, resolved to its
	// project root (folder containing .git / go.mod / …). This means cd'ing
	// between projects updates the label and color, but cd'ing inside a
	// project keeps both stable.
	cwd := p.CurrentCwd()
	root := project.Root(cwd)
	color := th.ProjectColor(root)
	label := project.Label(root)
	// If the pane is inside a subdir of its project root, append it so the
	// user still sees where the shell is — e.g. "booksic/src".
	if cwd != "" && cwd != root {
		if rel, ok := relPath(root, cwd); ok && rel != "." {
			label = label + "/" + rel
		}
	}

	borderStyle := lipgloss.RoundedBorder()
	borderColor := color
	if focused {
		borderStyle = lipgloss.ThickBorder()
	}
	if glow {
		borderStyle = lipgloss.DoubleBorder()
		borderColor = th.GlowColor()
	}

	labelStyle := lipgloss.NewStyle().
		Foreground(lipgloss.Color("#000000")).
		Background(borderColor).
		Bold(true).
		Padding(0, 1)
	labelRendered := labelStyle.Render(label)

	body := p.Render(focused)
	content := labelRendered + "\n" + body

	return lipgloss.NewStyle().
		Border(borderStyle).
		BorderForeground(borderColor).
		Width(innerW).
		Height(innerH + 1).
		Render(content)
}

// relPath returns the path of `p` relative to `base` (e.g. base=/a, p=/a/b/c
// returns "b/c"). Returns false if p isn't under base.
func relPath(base, p string) (string, bool) {
	if !strings.HasPrefix(p, base) {
		return "", false
	}
	rest := strings.TrimPrefix(p, base)
	rest = strings.TrimPrefix(rest, "/")
	if rest == "" {
		return ".", true
	}
	return rest, true
}

func max1(n int) int {
	if n < 1 {
		return 1
	}
	return n
}
