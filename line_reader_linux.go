//go:build linux

package main

import (
	"fmt"
	"io"
	"os"
	"syscall"
	"unicode/utf8"
	"unsafe"
)

func ioctl(fd int, req uintptr, arg unsafe.Pointer) error {
	_, _, errno := syscall.Syscall(syscall.SYS_IOCTL, uintptr(fd), req, uintptr(arg))
	if errno != 0 {
		return errno
	}
	return nil
}

func isTerminal(f *os.File) bool {
	var t syscall.Termios
	return ioctl(int(f.Fd()), syscall.TCGETS, unsafe.Pointer(&t)) == nil
}

const (
	inputNormal = iota
	inputEscape
	inputCSI
)

type terminalLineReader struct {
	file      *os.File
	out       io.Writer
	oldTerm   syscall.Termios
	raw       bool
	prompt    string
	line      []rune
	cursor    int
	history   []string
	histIndex int
	savedLine string
	inputMode int
	escBuf    []rune
}

func openTerminalLineReader(f *os.File, out io.Writer) lineReader {
	r := &terminalLineReader{file: f, out: out}
	var t syscall.Termios
	if ioctl(int(f.Fd()), syscall.TCGETS, unsafe.Pointer(&t)) != nil {
		return r
	}
	r.oldTerm = t
	r.raw = true
	raw := rawTermios(t)
	ioctl(int(f.Fd()), syscall.TCSETS, unsafe.Pointer(&raw))
	return r
}

func rawTermios(t syscall.Termios) syscall.Termios {
	t.Iflag &^= syscall.IGNBRK | syscall.BRKINT | syscall.PARMRK | syscall.ISTRIP |
		syscall.INLCR | syscall.IGNCR | syscall.ICRNL | syscall.IXON
	t.Oflag |= syscall.OPOST | syscall.ONLCR
	t.Lflag &^= syscall.ECHO | syscall.ECHONL | syscall.ICANON | syscall.ISIG | syscall.IEXTEN
	t.Cflag &^= syscall.CSIZE | syscall.PARENB
	t.Cflag |= syscall.CS8
	t.Cc[syscall.VMIN] = 1
	t.Cc[syscall.VTIME] = 0
	return t
}

func (r *terminalLineReader) Close() error {
	if !r.raw {
		return nil
	}
	r.raw = false
	return ioctl(int(r.file.Fd()), syscall.TCSETS, unsafe.Pointer(&r.oldTerm))
}

func (r *terminalLineReader) render() {
	fmt.Fprintf(r.out, "\r\033[2K%s%s\r\033[%dC", r.prompt, string(r.line),
		utf8.RuneCountInString(r.prompt)+r.cursor)
}

func (r *terminalLineReader) beginLine(prompt string) {
	r.prompt = prompt
	r.line = nil
	r.cursor = 0
	r.histIndex = len(r.history)
	r.savedLine = ""
	r.inputMode = inputNormal
	r.escBuf = nil
	r.render()
}

func (r *terminalLineReader) ReadLine(prompt string) (string, error) {
	return r.readLine(prompt, true)
}

func (r *terminalLineReader) ReadLineNoHistory(prompt string) (string, error) {
	return r.readLine(prompt, false)
}

func (r *terminalLineReader) readLine(prompt string, record bool) (string, error) {
	r.beginLine(prompt)
	var pending []byte
	for {
		buf := make([]byte, 1)
		n, err := r.file.Read(buf)
		if err != nil {
			fmt.Fprintln(r.out)
			return "", err
		}
		if n == 0 {
			continue
		}
		pending = append(pending, buf[0])
		ch, size := utf8.DecodeRune(pending)
		if ch == utf8.RuneError && size == 1 && len(pending) < utf8.UTFMax {
			continue
		}
		pending = pending[size:]
		line, submitted, err := r.handleInput(ch)
		if err != nil {
			return "", err
		}
		if !submitted {
			continue
		}
		if record && line != "" && (len(r.history) == 0 || r.history[len(r.history)-1] != line) {
			r.history = append(r.history, line)
		}
		r.histIndex = len(r.history)
		r.savedLine = ""
		return line, nil
	}
}

func (r *terminalLineReader) setLine(s string) {
	r.line = []rune(s)
	r.cursor = len(r.line)
}

func (r *terminalLineReader) historyPrev() {
	if len(r.history) == 0 {
		return
	}
	if r.histIndex == len(r.history) {
		r.savedLine = string(r.line)
	}
	if r.histIndex > 0 {
		r.histIndex--
	}
	r.setLine(r.history[r.histIndex])
}

func (r *terminalLineReader) historyNext() {
	if r.histIndex >= len(r.history) {
		return
	}
	r.histIndex++
	if r.histIndex == len(r.history) {
		r.setLine(r.savedLine)
	} else {
		r.setLine(r.history[r.histIndex])
	}
}

func (r *terminalLineReader) handleSequence(seq string) {
	switch seq {
	case "A":
		r.historyPrev()
	case "B":
		r.historyNext()
	case "C":
		if r.cursor < len(r.line) {
			r.cursor++
		}
	case "D":
		if r.cursor > 0 {
			r.cursor--
		}
	case "H", "1~", "7~":
		r.cursor = 0
	case "F", "4~", "8~":
		r.cursor = len(r.line)
	case "3~":
		if r.cursor < len(r.line) {
			r.line = append(r.line[:r.cursor], r.line[r.cursor+1:]...)
		}
	}
}

func (r *terminalLineReader) handleInput(ch rune) (string, bool, error) {
	switch r.inputMode {
	case inputEscape:
		if ch == '[' || ch == 'O' {
			r.inputMode = inputCSI
			r.escBuf = nil
		} else {
			r.inputMode = inputNormal
		}
		return "", false, nil
	case inputCSI:
		r.escBuf = append(r.escBuf, ch)
		if ch >= 0x40 && ch <= 0x7e {
			r.handleSequence(string(r.escBuf))
			r.inputMode = inputNormal
			r.escBuf = nil
			r.render()
		}
		return "", false, nil
	}

	switch ch {
	case 0x1b:
		r.inputMode = inputEscape
		return "", false, nil
	case '\r', '\n':
		line := string(r.line)
		fmt.Fprintln(r.out)
		r.line = nil
		r.cursor = 0
		return line, true, nil
	case '\b', 0x7f:
		if r.cursor > 0 {
			r.line = append(r.line[:r.cursor-1], r.line[r.cursor:]...)
			r.cursor--
		}
	case 0x03:
		return "", false, errInterrupt
	case 0x04:
		if len(r.line) == 0 {
			return "", false, io.EOF
		}
		if r.cursor < len(r.line) {
			r.line = append(r.line[:r.cursor], r.line[r.cursor+1:]...)
		}
	case 0x15:
		r.line = nil
		r.cursor = 0
	case 0x01:
		r.cursor = 0
	case 0x05:
		r.cursor = len(r.line)
	default:
		if ch < 0x20 {
			return "", false, nil
		}
		r.line = append(r.line, ' ')
		copy(r.line[r.cursor+1:], r.line[r.cursor:])
		r.line[r.cursor] = ch
		r.cursor++
	}
	r.render()
	return "", false, nil
}

func (r *terminalLineReader) currentLine() string { return string(r.line) }
