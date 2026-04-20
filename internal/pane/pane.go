package pane

import (
	"crypto/rand"
	"encoding/hex"
	"fmt"
	"io"
	"os"
	"os/exec"
	"strings"
	"sync"
	"sync/atomic"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/creack/pty"
	"github.com/hinshun/vt10x"
)

type DirtyMsg struct{ ID string }

type ExitMsg struct{ ID string }

type Pane struct {
	ID      string
	Project string // absolute folder path (tab this pane was opened for)
	Cwd     string // where shell was spawned

	pty *os.File
	cmd *exec.Cmd
	vt  vt10x.Terminal

	cols, rows int
	mu         sync.Mutex
	dead       atomic.Bool

	NeedsAttention bool

	currentCwd atomic.Value // string; updated asynchronously by app tick

	prog *tea.Program
}

func newID() string {
	var b [8]byte
	_, _ = rand.Read(b[:])
	return hex.EncodeToString(b[:])
}

func New(project, cwd, shell string) (*Pane, error) {
	id := newID()
	cmd := exec.Command(shell, "-l")
	cmd.Dir = cwd
	cmd.Env = append(os.Environ(),
		"CLAUDX_PANE_ID="+id,
		"TERM=xterm-256color",
		"COLORTERM=truecolor",
	)
	cols, rows := 80, 24
	f, err := pty.StartWithSize(cmd, &pty.Winsize{Rows: uint16(rows), Cols: uint16(cols)})
	if err != nil {
		return nil, err
	}
	t := vt10x.New(vt10x.WithSize(cols, rows))
	p := &Pane{
		ID: id, Project: project, Cwd: cwd,
		pty: f, cmd: cmd, vt: t,
		cols: cols, rows: rows,
	}
	go p.readLoop()
	return p, nil
}

func (p *Pane) Attach(prog *tea.Program) { p.prog = prog }

func (p *Pane) readLoop() {
	buf := make([]byte, 8192)
	for {
		n, err := p.pty.Read(buf)
		if n > 0 {
			p.mu.Lock()
			_, _ = p.vt.Write(buf[:n])
			p.mu.Unlock()
			if p.prog != nil {
				p.prog.Send(DirtyMsg{ID: p.ID})
			}
		}
		if err != nil {
			p.dead.Store(true)
			if p.prog != nil {
				p.prog.Send(ExitMsg{ID: p.ID})
			}
			if err != io.EOF {
				return
			}
			return
		}
	}
}

func (p *Pane) Write(data []byte) {
	if p.dead.Load() {
		return
	}
	_, _ = p.pty.Write(data)
}

func (p *Pane) Resize(cols, rows int) {
	if cols <= 0 || rows <= 0 {
		return
	}
	if cols == p.cols && rows == p.rows {
		return
	}
	p.cols, p.rows = cols, rows
	p.mu.Lock()
	p.vt.Resize(cols, rows)
	p.mu.Unlock()
	_ = vt10x.ResizePty(p.pty, cols, rows)
}

func (p *Pane) Cols() int  { return p.cols }
func (p *Pane) Rows() int  { return p.rows }
func (p *Pane) Dead() bool { return p.dead.Load() }
func (p *Pane) PID() int {
	if p.cmd != nil && p.cmd.Process != nil {
		return p.cmd.Process.Pid
	}
	return 0
}

// CurrentCwd returns the latest known working directory of the pane's shell.
// Falls back to the initial spawn directory if the async refresh hasn't
// produced a value yet.
func (p *Pane) CurrentCwd() string {
	if v := p.currentCwd.Load(); v != nil {
		if s, ok := v.(string); ok && s != "" {
			return s
		}
	}
	return p.Cwd
}

// SetCurrentCwd updates the cached cwd. Called by the app's periodic refresh.
func (p *Pane) SetCurrentCwd(s string) {
	if s == "" {
		return
	}
	p.currentCwd.Store(s)
}

func (p *Pane) Close() {
	_ = p.pty.Close()
	if p.cmd != nil && p.cmd.Process != nil {
		_ = p.cmd.Process.Kill()
	}
}

// Render produces a styled string of size cols x rows (no trailing newline on
// the last row). Colors from the virtual terminal are emitted as ANSI 256
// escape sequences directly into the string; Bubble Tea preserves them. When
// `showCursor` is true and the underlying terminal wants its cursor visible
// (DECTCEM), the cursor cell is drawn in reverse video so the user can tell
// where input will land.
func (p *Pane) Render(showCursor bool) string {
	p.mu.Lock()
	defer p.mu.Unlock()
	cur := p.vt.Cursor()
	cursorVisible := showCursor && p.vt.CursorVisible()
	var b strings.Builder
	b.Grow(p.cols * p.rows * 4)
	var lastFG, lastBG vt10x.Color
	fgSet, bgSet := false, false
	for y := 0; y < p.rows; y++ {
		for x := 0; x < p.cols; x++ {
			g := p.vt.Cell(x, y)
			if !fgSet || g.FG != lastFG {
				writeFG(&b, g.FG)
				lastFG = g.FG
				fgSet = true
			}
			if !bgSet || g.BG != lastBG {
				writeBG(&b, g.BG)
				lastBG = g.BG
				bgSet = true
			}
			isCursor := cursorVisible && x == cur.X && y == cur.Y
			if isCursor {
				b.WriteString("\x1b[7m")
			}
			ch := g.Char
			if ch < 0x20 || ch == 0 {
				ch = ' '
			}
			b.WriteRune(ch)
			if isCursor {
				b.WriteString("\x1b[27m")
			}
		}
		b.WriteString("\x1b[0m")
		fgSet, bgSet = false, false
		if y < p.rows-1 {
			b.WriteByte('\n')
		}
	}
	return b.String()
}

func writeFG(b *strings.Builder, c vt10x.Color) {
	if c == vt10x.DefaultFG {
		b.WriteString("\x1b[39m")
		return
	}
	if c < 256 {
		fmt.Fprintf(b, "\x1b[38;5;%dm", int(c))
		return
	}
	// truecolor fallback (vt10x may encode RGB as 1<<24 | RGB for some cases)
	b.WriteString("\x1b[39m")
}

func writeBG(b *strings.Builder, c vt10x.Color) {
	if c == vt10x.DefaultBG {
		b.WriteString("\x1b[49m")
		return
	}
	if c < 256 {
		fmt.Fprintf(b, "\x1b[48;5;%dm", int(c))
		return
	}
	b.WriteString("\x1b[49m")
}
