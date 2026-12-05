//go:build linux

package main

import (
	"bytes"
	"io"
	"os"
	"strings"
	"syscall"
	"testing"
)

func newTestTermReader() (*terminalLineReader, *bytes.Buffer) {
	out := &bytes.Buffer{}
	return &terminalLineReader{out: out}, out
}

func feedInput(r *terminalLineReader, input string) (string, bool, error) {
	var submitted string
	var done bool
	for _, ch := range input {
		line, ok, err := r.handleInput(ch)
		if err != nil {
			return "", false, err
		}
		if ok {
			submitted, done = line, true
		}
	}
	return submitted, done, nil
}

func TestTerminalHistoryRecall(t *testing.T) {
	r, out := newTestTermReader()
	r.history = []string{"ni3", "hao"}
	r.beginLine("ineb> ")

	for _, tc := range []struct {
		keys string
		want string
	}{
		{"\x1b[A", "hao"},
		{"\x1b[A", "ni3"},
		{"\x1b[B", "hao"},
		{"\x1b[B", ""},
		{"\x1bOA", "hao"},
		{"\x1b[B", ""},
	} {
		if _, _, err := feedInput(r, tc.keys); err != nil {
			t.Fatal(err)
		}
		if got := r.currentLine(); got != tc.want {
			t.Errorf("after %q, line = %q, want %q", tc.keys, got, tc.want)
		}
	}
	if !strings.Contains(out.String(), "ineb>") {
		t.Errorf("prompt not rendered: %q", out.String())
	}
}

func TestTerminalEditRecalledLine(t *testing.T) {
	r, _ := newTestTermReader()
	r.history = []string{"ni3"}
	r.beginLine("ineb> ")
	if _, _, err := feedInput(r, "\x1b[A"); err != nil {
		t.Fatal(err)
	}
	if got := r.currentLine(); got != "ni3" {
		t.Fatalf("recalled line = %q, want ni3", got)
	}
	line, ok, err := feedInput(r, "hao\r")
	if err != nil || !ok || line != "ni3hao" {
		t.Errorf("edited submit = %q, %v, %v; want ni3hao", line, ok, err)
	}
}

func TestTerminalEditing(t *testing.T) {
	r, _ := newTestTermReader()
	r.beginLine("ineb> ")
	if _, _, err := feedInput(r, "abcd"); err != nil {
		t.Fatal(err)
	}
	if _, _, err := feedInput(r, "\x7f"); err != nil {
		t.Fatal(err)
	}
	if got := r.currentLine(); got != "abc" {
		t.Errorf("after backspace = %q, want abc", got)
	}
	if _, _, err := feedInput(r, "\x1b[D\x1b[DX"); err != nil {
		t.Fatal(err)
	}
	if got := r.currentLine(); got != "aXbc" {
		t.Errorf("after cursor move + insert = %q, want aXbc", got)
	}
	if _, _, err := feedInput(r, "\x1b[3~"); err != nil {
		t.Fatal(err)
	}
	if got := r.currentLine(); got != "aXc" {
		t.Errorf("after delete = %q, want aXc", got)
	}
	if _, _, err := feedInput(r, "\x15"); err != nil {
		t.Fatal(err)
	}
	if got := r.currentLine(); got != "" {
		t.Errorf("after clear = %q, want empty", got)
	}
	if _, _, err := feedInput(r, "\x03"); err != errInterrupt {
		t.Errorf("Ctrl+C = %v, want errInterrupt", err)
	}
	if _, _, err := feedInput(r, "\x04"); err != io.EOF {
		t.Errorf("Ctrl+D on empty = %v, want io.EOF", err)
	}
}

func TestRawTermiosKeepsNewlineMapping(t *testing.T) {
	raw := rawTermios(syscall.Termios{})
	if raw.Oflag&syscall.OPOST == 0 || raw.Oflag&syscall.ONLCR == 0 {
		t.Errorf("OPOST/ONLCR not set: Oflag = %#x", raw.Oflag)
	}
	if raw.Lflag&syscall.ICANON != 0 || raw.Lflag&syscall.ECHO != 0 {
		t.Errorf("canonical mode or echo still enabled: Lflag = %#x", raw.Lflag)
	}
	if raw.Cc[syscall.VMIN] != 1 || raw.Cc[syscall.VTIME] != 0 {
		t.Errorf("unexpected VMIN/VTIME: %d/%d", raw.Cc[syscall.VMIN], raw.Cc[syscall.VTIME])
	}
}

func TestTerminalReadLineFromPipe(t *testing.T) {
	pr, pw, err := os.Pipe()
	if err != nil {
		t.Fatal(err)
	}
	out := &bytes.Buffer{}
	r := &terminalLineReader{file: pr, out: out}
	if _, err := pw.Write([]byte("你好\r\x1b[A\r")); err != nil {
		t.Fatal(err)
	}
	pw.Close()
	defer pr.Close()

	line, err := r.readLine("ineb> ", true)
	if err != nil || line != "你好" {
		t.Fatalf("first line = %q, %v; want 你好", line, err)
	}
	if len(r.history) != 1 || r.history[0] != "你好" {
		t.Fatalf("history = %v", r.history)
	}
	line, err = r.readLine("ineb> ", true)
	if err != nil || line != "你好" {
		t.Fatalf("recalled line = %q, %v; want 你好", line, err)
	}
}
