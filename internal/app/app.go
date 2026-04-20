package app

import (
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"time"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"

	"github.com/andresomar/claudx/internal/config"
	"github.com/andresomar/claudx/internal/hook"
	"github.com/andresomar/claudx/internal/pane"
	"github.com/andresomar/claudx/internal/project"
	"github.com/andresomar/claudx/internal/tab"
	"github.com/andresomar/claudx/internal/theme"
)

type tickMsg time.Time

func tickCmd() tea.Cmd {
	return tea.Tick(time.Second, func(t time.Time) tea.Msg { return tickMsg(t) })
}

type Model struct {
	Cfg       config.Config
	Theme     *theme.Theme
	Tabs      []*tab.Tab
	Active    int
	W, H      int
	leader    bool
	attention map[string]bool
	prog      *tea.Program
	quitting  bool
	lastKey   string // for debug visibility
	lastCmd   string // for debug visibility — what matched in handleCommand
	mouseOn   bool
	tabSpans  []tabSpan
}

// tabSpan records the column range of a rendered tab header so mouse clicks
// in the tab bar can be mapped back to a tab index.
type tabSpan struct {
	start, end, idx int
}

func New(cfg config.Config, startDir string) *Model {
	th := theme.New(cfg.Palette, cfg.ProjectColors, cfg.GlowColor)
	abs, err := filepath.Abs(startDir)
	if err != nil {
		abs = startDir
	}
	p, err := pane.New(abs, abs, cfg.Shell)
	if err != nil {
		// first pane failure is fatal — caller will see the error via Run()
		panic(err)
	}
	t := &tab.Tab{Project: abs, Panes: []*pane.Pane{p}, Active: 0}
	return &Model{
		Cfg:       cfg,
		Theme:     th,
		Tabs:      []*tab.Tab{t},
		Active:    0,
		attention: map[string]bool{},
		mouseOn:   false, // default off so native text selection + Cmd+C work
	}
}

func (m *Model) SetProgram(p *tea.Program) {
	m.prog = p
	for _, t := range m.Tabs {
		for _, pn := range t.Panes {
			pn.Attach(p)
		}
	}
}

func (m *Model) Init() tea.Cmd {
	return tea.Batch(tickCmd(), refreshCwdCmd(m.allPanes()))
}

func (m *Model) allPanes() []*pane.Pane {
	var out []*pane.Pane
	for _, t := range m.Tabs {
		out = append(out, t.Panes...)
	}
	return out
}

func (m *Model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {

	case tea.WindowSizeMsg:
		m.W, m.H = msg.Width, msg.Height
		return m, nil

	case pane.DirtyMsg:
		return m, nil

	case tickMsg:
		return m, tea.Batch(tickCmd(), refreshCwdCmd(m.allPanes()))

	case cwdRefreshedMsg:
		return m, nil

	case pane.ExitMsg:
		m.removePane(msg.ID)
		if len(m.Tabs) == 0 {
			m.quitting = true
			return m, tea.Quit
		}
		return m, nil

	case hook.AttentionMsg:
		m.attention[msg.PaneID] = true
		return m, nil

	case tea.KeyMsg:
		return m.handleKey(msg)

	case tea.MouseMsg:
		return m.handleMouse(msg)
	}
	return m, nil
}

func (m *Model) handleMouse(ev tea.MouseMsg) (tea.Model, tea.Cmd) {
	// Only react to a left-button press; ignore motion/release/wheel so the
	// TUI doesn't flood on hover and Option-drag still reaches the terminal
	// for native copy-paste.
	if ev.Type != tea.MouseLeft {
		return m, nil
	}
	// Tab bar click (row 0).
	if ev.Y == 0 {
		for _, s := range m.tabSpans {
			if ev.X >= s.start && ev.X < s.end {
				if s.idx != m.Active {
					m.Active = s.idx
				}
				return m, nil
			}
		}
		return m, nil
	}
	// Pane body click → focus the pane under the cursor.
	t := m.currentTab()
	if t == nil {
		return m, nil
	}
	bodyY := ev.Y - 1      // minus tab bar row
	bodyH := m.H - 2       // minus tab bar + status line
	if bodyY < 0 || bodyY >= bodyH {
		return m, nil
	}
	if idx, ok := t.SlotAt(m.W, bodyH, ev.X, bodyY); ok {
		t.Active = idx
		if idx >= 0 && idx < len(t.Panes) {
			delete(m.attention, t.Panes[idx].ID)
		}
	}
	return m, nil
}

func (m *Model) handleKey(k tea.KeyMsg) (tea.Model, tea.Cmd) {
	ks := k.String()
	m.lastKey = ks
	if m.leader {
		m.leader = false
		return m.handleCommand(ks)
	}
	if ks == m.Cfg.Keybinds.Leader {
		m.leader = true
		return m, nil
	}
	// Clear attention on the focused pane when the user types into it.
	if t := m.currentTab(); t != nil && len(t.Panes) > 0 {
		active := t.Panes[t.Active]
		delete(m.attention, active.ID)
		if b := keyToBytes(k); b != nil {
			active.Write(b)
		}
	}
	return m, nil
}

func (m *Model) handleCommand(ks string) (tea.Model, tea.Cmd) {
	kb := m.Cfg.Keybinds
	switch ks {
	case kb.Quit:
		m.lastCmd = "quit"
		m.quitting = true
		return m, tea.Quit
	case kb.NewTab:
		m.lastCmd = "new-tab"
		m.newTab()
	case kb.VSplit:
		m.lastCmd = "split"
		m.splitCurrent()
	case kb.HSplit:
		m.lastCmd = "split"
		m.splitCurrent()
	case kb.Zoom:
		m.lastCmd = "zoom"
		if t := m.currentTab(); t != nil {
			t.Zoomed = !t.Zoomed
		}
	case kb.Close:
		m.lastCmd = "close"
		m.closeCurrentPane()
	case kb.NextTab:
		m.lastCmd = "next-tab"
		if len(m.Tabs) > 0 {
			m.Active = (m.Active + 1) % len(m.Tabs)
		}
	case kb.PrevTab:
		m.lastCmd = "prev-tab"
		if len(m.Tabs) > 0 {
			m.Active = (m.Active - 1 + len(m.Tabs)) % len(m.Tabs)
		}
	case kb.NextPane, "right", "down", "ctrl+right", "ctrl+down",
		"shift+right", "shift+down", "alt+right", "alt+down":
		m.lastCmd = "next-pane (" + ks + ")"
		if t := m.currentTab(); t != nil && len(t.Panes) > 0 {
			t.Active = (t.Active + 1) % len(t.Panes)
			delete(m.attention, t.Panes[t.Active].ID)
		}
	case "left", "up", "ctrl+left", "ctrl+up",
		"shift+left", "shift+up", "alt+left", "alt+up":
		m.lastCmd = "prev-pane (" + ks + ")"
		if t := m.currentTab(); t != nil && len(t.Panes) > 0 {
			t.Active = (t.Active - 1 + len(t.Panes)) % len(t.Panes)
			delete(m.attention, t.Panes[t.Active].ID)
		}
	case kb.Layout:
		m.lastCmd = "layout"
		if t := m.currentTab(); t != nil {
			t.Layout = t.Layout.Next()
		}
	case kb.MouseToggle:
		m.mouseOn = !m.mouseOn
		if m.mouseOn {
			m.lastCmd = "mouse on"
			return m, tea.EnableMouseCellMotion
		}
		m.lastCmd = "mouse off"
		return m, tea.DisableMouse
	default:
		m.lastCmd = "unknown (" + ks + ")"
	}
	return m, nil
}

func (m *Model) currentTab() *tab.Tab {
	if m.Active < 0 || m.Active >= len(m.Tabs) {
		return nil
	}
	return m.Tabs[m.Active]
}

func (m *Model) activePane() *pane.Pane {
	t := m.currentTab()
	if t == nil || len(t.Panes) == 0 {
		return nil
	}
	return t.Panes[t.Active]
}

func (m *Model) newTab() {
	src := m.activePane()
	start := "."
	if src != nil {
		start = src.CurrentCwd()
	}
	p, err := pane.New(start, start, m.Cfg.Shell)
	if err != nil {
		return
	}
	if m.prog != nil {
		p.Attach(m.prog)
	}
	t := &tab.Tab{Project: start, Panes: []*pane.Pane{p}, Active: 0}
	m.Tabs = append(m.Tabs, t)
	m.Active = len(m.Tabs) - 1
}

func (m *Model) splitCurrent() {
	t := m.currentTab()
	if t == nil {
		return
	}
	src := t.Panes[t.Active]
	start := src.CurrentCwd()
	p, err := pane.New(t.Project, start, m.Cfg.Shell)
	if err != nil {
		return
	}
	if m.prog != nil {
		p.Attach(m.prog)
	}
	t.Panes = append(t.Panes, p)
	t.Active = len(t.Panes) - 1
	t.Zoomed = false
}

func (m *Model) closeCurrentPane() {
	t := m.currentTab()
	if t == nil || len(t.Panes) == 0 {
		return
	}
	p := t.Panes[t.Active]
	p.Close()
	m.removePane(p.ID)
}

func (m *Model) removePane(id string) {
	for ti, t := range m.Tabs {
		for pi, p := range t.Panes {
			if p.ID == id {
				delete(m.attention, id)
				t.Panes = append(t.Panes[:pi], t.Panes[pi+1:]...)
				if t.Active >= len(t.Panes) {
					t.Active = len(t.Panes) - 1
				}
				if t.Active < 0 {
					t.Active = 0
				}
				if len(t.Panes) == 0 {
					m.Tabs = append(m.Tabs[:ti], m.Tabs[ti+1:]...)
					if m.Active >= len(m.Tabs) {
						m.Active = len(m.Tabs) - 1
					}
					if m.Active < 0 {
						m.Active = 0
					}
				}
				return
			}
		}
	}
}

func (m *Model) View() string {
	if m.quitting || m.W == 0 || m.H == 0 {
		return ""
	}
	bar := m.renderTabBar(m.W)
	status := m.renderStatus(m.W)
	barH := lipgloss.Height(bar)
	statusH := lipgloss.Height(status)
	body := ""
	if t := m.currentTab(); t != nil {
		body = t.Render(m.W, m.H-barH-statusH, m.Theme, m.attention)
	}
	return bar + "\n" + body + "\n" + status
}

func (m *Model) renderStatus(w int) string {
	kb := m.Cfg.Keybinds
	var left string
	if m.leader {
		hint := kb.NewTab + " tab  " +
			kb.VSplit + " split  " +
			kb.Zoom + " zoom  " +
			kb.Layout + " layout  " +
			kb.Close + " close  " +
			kb.NextTab + "/" + kb.PrevTab + " tab-nav  " +
			"←↑↓→ pane-nav  " +
			kb.MouseToggle + " mouse  " +
			kb.Quit + " quit"
		left = lipgloss.NewStyle().
			Background(m.Theme.GlowColor()).
			Foreground(lipgloss.Color("#000000")).
			Bold(true).
			Padding(0, 1).
			Render("● LEADER") + " " +
			lipgloss.NewStyle().Foreground(lipgloss.Color("#AAAAAA")).Render(hint)
	} else {
		mouseState := "off (drag to select, " + kb.Leader + " " + kb.MouseToggle + " to enable clicks)"
		if m.mouseOn {
			mouseState = "on (click tabs/panes; ⌥+drag to select)"
		}
		left = lipgloss.NewStyle().Foreground(lipgloss.Color("#666666")).
			Render("leader: " + kb.Leader + "  •  mouse: " + mouseState)
	}
	right := ""
	if m.lastKey != "" || m.lastCmd != "" {
		parts := []string{}
		if m.lastKey != "" {
			parts = append(parts, "key: "+m.lastKey)
		}
		if m.lastCmd != "" {
			parts = append(parts, "cmd: "+m.lastCmd)
		}
		right = lipgloss.NewStyle().Foreground(lipgloss.Color("#666666")).
			Render(strings.Join(parts, "  "))
	}
	lw := lipgloss.Width(left)
	rw := lipgloss.Width(right)
	gap := w - lw - rw
	if gap < 1 {
		gap = 1
	}
	return left + strings.Repeat(" ", gap) + right
}

func (m *Model) renderTabBar(w int) string {
	if len(m.Tabs) == 0 {
		m.tabSpans = nil
		return ""
	}
	parts := make([]string, 0, len(m.Tabs))
	spans := make([]tabSpan, 0, len(m.Tabs))
	col := 0
	for i, t := range m.Tabs {
		// Tab label/color follow the tab's *active pane's* current project
		// root so the bar updates when the user cd's into another project.
		tabRoot := t.Project
		if len(t.Panes) > 0 {
			ap := t.Panes[t.Active]
			tabRoot = project.Root(ap.CurrentCwd())
		}
		color := m.Theme.ProjectColor(tabRoot)
		label := project.Label(tabRoot)
		hasAttention := false
		for _, p := range t.Panes {
			if m.attention[p.ID] {
				hasAttention = true
				break
			}
		}
		indicator := ""
		if hasAttention {
			indicator = "●"
		}
		text := " " + label + " " + indicator
		style := lipgloss.NewStyle().
			Foreground(color).
			Padding(0, 1)
		if i == m.Active {
			style = style.
				Background(color).
				Foreground(lipgloss.Color("#000000")).
				Bold(true)
		}
		if hasAttention {
			style = style.Foreground(m.Theme.GlowColor())
			if i == m.Active {
				style = style.Background(m.Theme.GlowColor()).Foreground(lipgloss.Color("#000000"))
			}
		}
		rendered := style.Render(text)
		parts = append(parts, rendered)
		tw := lipgloss.Width(rendered)
		spans = append(spans, tabSpan{start: col, end: col + tw, idx: i})
		col += tw + 1 // +1 for the space separator between tabs
	}
	m.tabSpans = spans
	line := strings.Join(parts, " ")
	// pad/truncate to width
	lw := lipgloss.Width(line)
	if lw < w {
		line = line + strings.Repeat(" ", w-lw)
	}
	return lipgloss.NewStyle().Width(w).Render(line)
}

type cwdRefreshedMsg struct{}

// refreshCwdCmd runs a single lsof call across every pane's PID and pushes the
// results back into each pane. Consolidating into one process saves ~N×30ms
// per tick on macOS.
func refreshCwdCmd(panes []*pane.Pane) tea.Cmd {
	return func() tea.Msg {
		if len(panes) == 0 {
			return cwdRefreshedMsg{}
		}
		pids := make([]string, 0, len(panes))
		byPID := make(map[int]*pane.Pane, len(panes))
		for _, p := range panes {
			if pid := p.PID(); pid > 0 {
				pids = append(pids, strconv.Itoa(pid))
				byPID[pid] = p
			}
		}
		if len(pids) == 0 {
			return cwdRefreshedMsg{}
		}
		out, err := exec.Command("lsof", "-a", "-p", strings.Join(pids, ","), "-d", "cwd", "-Fpn").Output()
		if err != nil {
			return cwdRefreshedMsg{}
		}
		var currentPID int
		for _, line := range strings.Split(string(out), "\n") {
			if len(line) == 0 {
				continue
			}
			switch line[0] {
			case 'p':
				currentPID, _ = strconv.Atoi(line[1:])
			case 'n':
				if p, ok := byPID[currentPID]; ok {
					p.SetCurrentCwd(line[1:])
				}
			}
		}
		return cwdRefreshedMsg{}
	}
}
