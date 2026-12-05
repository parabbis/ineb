//go:build !linux

package term

import (
	"bufio"
	"io"
	"os"
)

func isTerminal(f *os.File) bool { return false }

func openTerminalReader(f *os.File, out io.Writer) Reader {
	return &scannerReader{scanner: bufio.NewScanner(f), out: out}
}
