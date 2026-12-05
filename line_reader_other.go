//go:build !linux

package main

import (
	"bufio"
	"io"
	"os"
)

func isTerminal(f *os.File) bool { return false }

func openTerminalLineReader(f *os.File, out io.Writer) lineReader {
	return &scannerLineReader{scanner: bufio.NewScanner(f), out: out}
}
