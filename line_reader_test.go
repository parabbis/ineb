package main

import (
	"bufio"
	"bytes"
	"io"
	"strings"
	"testing"
)

func TestScannerLineReader(t *testing.T) {
	out := &bytes.Buffer{}
	r := &scannerLineReader{scanner: bufio.NewScanner(strings.NewReader("ni3\n1\n")), out: out}
	line, err := r.ReadLine("ineb> ")
	if err != nil || line != "ni3" {
		t.Fatalf("ReadLine = %q, %v; want ni3", line, err)
	}
	line, err = r.ReadLineNoHistory("choose: ")
	if err != nil || line != "1" {
		t.Fatalf("ReadLineNoHistory = %q, %v; want 1", line, err)
	}
	if _, err := r.ReadLine("ineb> "); err != io.EOF {
		t.Errorf("ReadLine at end = %v, want io.EOF", err)
	}
	if !strings.Contains(out.String(), "ineb> choose: ") {
		t.Errorf("prompts missing: %q", out.String())
	}
}
