package hook

import (
	"bufio"
	"encoding/json"
	"net"
	"os"
	"path/filepath"

	tea "github.com/charmbracelet/bubbletea"
)

type Event struct {
	PaneID string `json:"pane_id"`
	Kind   string `json:"kind"` // "stop" | "notification"
}

type AttentionMsg Event

func SocketPath() string {
	home, _ := os.UserHomeDir()
	return filepath.Join(home, ".claudx", "sock")
}

// Listen starts a unix socket listener. Each JSON line sent to the socket is
// decoded into an Event and forwarded to the Bubble Tea program as an
// AttentionMsg.
func Listen(p *tea.Program) error {
	sock := SocketPath()
	if err := os.MkdirAll(filepath.Dir(sock), 0o755); err != nil {
		return err
	}
	_ = os.Remove(sock)
	l, err := net.Listen("unix", sock)
	if err != nil {
		return err
	}
	go func() {
		defer l.Close()
		for {
			conn, err := l.Accept()
			if err != nil {
				return
			}
			go handle(conn, p)
		}
	}()
	return nil
}

func handle(conn net.Conn, p *tea.Program) {
	defer conn.Close()
	scanner := bufio.NewScanner(conn)
	for scanner.Scan() {
		var e Event
		if err := json.Unmarshal(scanner.Bytes(), &e); err != nil {
			continue
		}
		p.Send(AttentionMsg(e))
	}
}

// Notify is the client helper: connects to the socket and sends a single event.
// Used by the `claudx notify` subcommand invoked from Claude Code hooks.
func Notify(paneID, kind string) error {
	conn, err := net.Dial("unix", SocketPath())
	if err != nil {
		return err
	}
	defer conn.Close()
	b, _ := json.Marshal(Event{PaneID: paneID, Kind: kind})
	b = append(b, '\n')
	_, err = conn.Write(b)
	return err
}
