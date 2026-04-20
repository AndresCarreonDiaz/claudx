package app

import tea "github.com/charmbracelet/bubbletea"

// keyToBytes turns a Bubble Tea key message into the byte sequence that a
// terminal would send to the foreground process for that keypress. It handles
// the common cases we care about for shell + Claude Code use; anything it
// doesn't know about returns nil and is dropped.
func keyToBytes(k tea.KeyMsg) []byte {
	switch k.Type {
	case tea.KeyRunes:
		b := []byte(string(k.Runes))
		if k.Alt {
			return append([]byte{0x1b}, b...)
		}
		return b
	case tea.KeySpace:
		if k.Alt {
			return []byte{0x1b, ' '}
		}
		return []byte{' '}
	case tea.KeyEnter:
		return []byte{'\r'}
	case tea.KeyTab:
		return []byte{'\t'}
	case tea.KeyBackspace:
		return []byte{0x7f}
	case tea.KeyEsc:
		return []byte{0x1b}
	case tea.KeyUp:
		return []byte("\x1b[A")
	case tea.KeyDown:
		return []byte("\x1b[B")
	case tea.KeyRight:
		return []byte("\x1b[C")
	case tea.KeyLeft:
		return []byte("\x1b[D")
	case tea.KeyShiftTab:
		return []byte("\x1b[Z")
	case tea.KeyHome:
		return []byte("\x1b[H")
	case tea.KeyEnd:
		return []byte("\x1b[F")
	case tea.KeyPgUp:
		return []byte("\x1b[5~")
	case tea.KeyPgDown:
		return []byte("\x1b[6~")
	case tea.KeyDelete:
		return []byte("\x1b[3~")
	case tea.KeyF1:
		return []byte("\x1bOP")
	case tea.KeyF2:
		return []byte("\x1bOQ")
	case tea.KeyF3:
		return []byte("\x1bOR")
	case tea.KeyF4:
		return []byte("\x1bOS")
	case tea.KeyF5:
		return []byte("\x1b[15~")
	case tea.KeyF6:
		return []byte("\x1b[17~")
	case tea.KeyF7:
		return []byte("\x1b[18~")
	case tea.KeyF8:
		return []byte("\x1b[19~")
	case tea.KeyF9:
		return []byte("\x1b[20~")
	case tea.KeyF10:
		return []byte("\x1b[21~")
	case tea.KeyF11:
		return []byte("\x1b[23~")
	case tea.KeyF12:
		return []byte("\x1b[24~")
	}
	// Control characters: KeyCtrlA..KeyCtrlZ map cleanly.
	if b, ok := ctrlByte(k.Type); ok {
		return []byte{b}
	}
	return nil
}

func ctrlByte(t tea.KeyType) (byte, bool) {
	switch t {
	case tea.KeyCtrlAt:
		return 0x00, true
	case tea.KeyCtrlA:
		return 0x01, true
	case tea.KeyCtrlB:
		return 0x02, true
	case tea.KeyCtrlC:
		return 0x03, true
	case tea.KeyCtrlD:
		return 0x04, true
	case tea.KeyCtrlE:
		return 0x05, true
	case tea.KeyCtrlF:
		return 0x06, true
	case tea.KeyCtrlG:
		return 0x07, true
	case tea.KeyCtrlH:
		return 0x08, true
	case tea.KeyCtrlI:
		return 0x09, true
	case tea.KeyCtrlJ:
		return 0x0a, true
	case tea.KeyCtrlK:
		return 0x0b, true
	case tea.KeyCtrlL:
		return 0x0c, true
	case tea.KeyCtrlM:
		return 0x0d, true
	case tea.KeyCtrlN:
		return 0x0e, true
	case tea.KeyCtrlO:
		return 0x0f, true
	case tea.KeyCtrlP:
		return 0x10, true
	case tea.KeyCtrlQ:
		return 0x11, true
	case tea.KeyCtrlR:
		return 0x12, true
	case tea.KeyCtrlS:
		return 0x13, true
	case tea.KeyCtrlT:
		return 0x14, true
	case tea.KeyCtrlU:
		return 0x15, true
	case tea.KeyCtrlV:
		return 0x16, true
	case tea.KeyCtrlW:
		return 0x17, true
	case tea.KeyCtrlX:
		return 0x18, true
	case tea.KeyCtrlY:
		return 0x19, true
	case tea.KeyCtrlZ:
		return 0x1a, true
	case tea.KeyCtrlOpenBracket:
		return 0x1b, true
	case tea.KeyCtrlBackslash:
		return 0x1c, true
	case tea.KeyCtrlCloseBracket:
		return 0x1d, true
	case tea.KeyCtrlCaret:
		return 0x1e, true
	case tea.KeyCtrlUnderscore:
		return 0x1f, true
	}
	return 0, false
}
