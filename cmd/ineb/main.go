package main

import (
	"fmt"
	"os"
	"strings"

	"ineb/internal/repl"
)

func main() {
	if len(os.Args) > 1 {
		line := strings.Join(os.Args[1:], " ")
		if line == "-h" || line == "--help" {
			fmt.Println("usage: ineb [pinyin ...]")
			fmt.Println("with no arguments, starts the interactive REPL")
			return
		}
		pick, ok := repl.TopPick(line)
		if !ok {
			fmt.Fprintf(os.Stderr, "no candidates for %q\n", line)
			os.Exit(1)
		}
		fmt.Println(pick)
		return
	}
	if err := repl.Run(os.Stdin, os.Stdout); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
