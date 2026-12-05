package main

import (
	"bufio"
	"errors"
	"fmt"
	"io"
	"os"
)

var errInterrupt = errors.New("interrupted")

type lineReader interface {
	ReadLine(prompt string) (string, error)
	ReadLineNoHistory(prompt string) (string, error)
	Close() error
}

type scannerLineReader struct {
	scanner *bufio.Scanner
	out     io.Writer
}

func (r *scannerLineReader) readLine(prompt string) (string, error) {
	fmt.Fprint(r.out, prompt)
	if !r.scanner.Scan() {
		if err := r.scanner.Err(); err != nil {
			return "", err
		}
		return "", io.EOF
	}
	return r.scanner.Text(), nil
}

func (r *scannerLineReader) ReadLine(prompt string) (string, error) {
	return r.readLine(prompt)
}

func (r *scannerLineReader) ReadLineNoHistory(prompt string) (string, error) {
	return r.readLine(prompt)
}

func (r *scannerLineReader) Close() error { return nil }

func newLineReader(in io.Reader, out io.Writer) lineReader {
	if f, ok := in.(*os.File); ok && isTerminal(f) {
		return openTerminalLineReader(f, out)
	}
	return &scannerLineReader{scanner: bufio.NewScanner(in), out: out}
}
