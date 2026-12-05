package term

import (
	"bufio"
	"errors"
	"fmt"
	"io"
	"os"
)

var ErrInterrupt = errors.New("interrupted")

type Reader interface {
	ReadLine(prompt string) (string, error)
	ReadLineNoHistory(prompt string) (string, error)
	Close() error
}

type scannerReader struct {
	scanner *bufio.Scanner
	out     io.Writer
}

func (r *scannerReader) readLine(prompt string) (string, error) {
	fmt.Fprint(r.out, prompt)
	if !r.scanner.Scan() {
		if err := r.scanner.Err(); err != nil {
			return "", err
		}
		return "", io.EOF
	}
	return r.scanner.Text(), nil
}

func (r *scannerReader) ReadLine(prompt string) (string, error) {
	return r.readLine(prompt)
}

func (r *scannerReader) ReadLineNoHistory(prompt string) (string, error) {
	return r.readLine(prompt)
}

func (r *scannerReader) Close() error { return nil }

func NewReader(in io.Reader, out io.Writer) Reader {
	if f, ok := in.(*os.File); ok && isTerminal(f) {
		return openTerminalReader(f, out)
	}
	return &scannerReader{scanner: bufio.NewScanner(in), out: out}
}
