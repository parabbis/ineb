package main

import (
	"fmt"
	"io"
	"os"
	"sort"
	"strconv"
	"strings"
)

var toneMarks = map[rune]rune{
	'ā': 'a', 'á': 'a', 'ǎ': 'a', 'à': 'a',
	'ē': 'e', 'é': 'e', 'ě': 'e', 'è': 'e',
	'ī': 'i', 'í': 'i', 'ǐ': 'i', 'ì': 'i',
	'ō': 'o', 'ó': 'o', 'ǒ': 'o', 'ò': 'o',
	'ū': 'u', 'ú': 'u', 'ǔ': 'u', 'ù': 'u',
	'ǖ': 'v', 'ǘ': 'v', 'ǚ': 'v', 'ǜ': 'v',
	'ü': 'v', 'ê': 'e', 'ḿ': 'm', 'ń': 'n', 'ň': 'n',
}

type pick struct {
	text  string
	freq  int
	order int
}

func normalize(s string) string {
	s = strings.ToLower(strings.TrimSpace(s))
	s = strings.ReplaceAll(s, "u:", "v")
	var b strings.Builder
	for _, r := range s {
		if r >= '1' && r <= '5' {
			continue
		}
		if mapped, ok := toneMarks[r]; ok {
			r = mapped
		}
		b.WriteRune(r)
	}
	return b.String()
}

func splitSyllables(s string) []string {
	memo := map[string][]string{"": {}}
	var split func(string) []string
	split = func(rest string) []string {
		if got, ok := memo[rest]; ok {
			return got
		}
		var best []string
		for i := 1; i <= len(rest); i++ {
			head := rest[:i]
			if _, ok := candidates[head]; !ok {
				continue
			}
			tail := split(rest[i:])
			if tail == nil {
				continue
			}
			parts := append([]string{head}, tail...)
			if best == nil || len(parts) < len(best) {
				best = parts
			}
		}
		memo[rest] = best
		return best
	}
	return split(s)
}

func syllablesFor(line string) []string {
	fields := strings.Fields(line)
	if len(fields) > 1 {
		syls := make([]string, 0, len(fields))
		for _, f := range fields {
			syls = append(syls, normalize(f))
		}
		return syls
	}
	s := normalize(line)
	if _, ok := candidates[s]; ok {
		return []string{s}
	}
	return splitSyllables(s)
}

func optionsFor(syls []string) []pick {
	if len(syls) == 0 || len(syls) > 5 {
		return nil
	}
	lists := make([][]rune, len(syls))
	for i, syl := range syls {
		chars := candidates[syl]
		if chars == "" {
			return nil
		}
		lists[i] = []rune(chars)
	}

	if len(syls) == 1 {
		opts := make([]pick, 0, len(lists[0]))
		for i, ch := range lists[0] {
			opts = append(opts, pick{text: string(ch), order: i})
		}
		return opts
	}

	var opts []pick
	var walk func(int, string, int)
	walk = func(i int, prefix string, order int) {
		if i == len(lists) {
			opts = append(opts, pick{text: prefix, freq: wordFreq[prefix], order: order})
			return
		}
		for j, ch := range lists[i] {
			walk(i+1, prefix+string(ch), order*10+j)
		}
	}
	walk(0, "", 0)
	sort.SliceStable(opts, func(i, j int) bool {
		if opts[i].freq != opts[j].freq {
			return opts[i].freq > opts[j].freq
		}
		return opts[i].order < opts[j].order
	})
	if len(opts) > 5 {
		opts = opts[:5]
	}
	return opts
}

func optionsForLine(line string) []pick {
	if opts := punctuationOptions(line); len(opts) > 0 {
		return opts
	}
	return optionsFor(syllablesFor(line))
}

func isQuit(s string) bool {
	switch s {
	case "q", "quit", ":q", ":quit", "exit", ":exit":
		return true
	}
	return false
}

func lispInlineExpr(line string) (string, bool) {
	for _, prefix := range []string{":lisp", ":l"} {
		if strings.HasPrefix(line, prefix) && len(line) > len(prefix) {
			rest := line[len(prefix):]
			if rest[0] == ' ' || rest[0] == '\t' {
				return strings.TrimSpace(rest), true
			}
		}
	}
	return "", false
}

func run(in io.Reader, out io.Writer) error {
	reader := newLineReader(in, out)
	defer reader.Close()
	var sentence strings.Builder
	lispEnv := newLispEnv(&sentence, out)

	fmt.Fprintln(out, "ineb> type a syllable (ni3) or several (ni hao) for compound picks. Type a mark such as ， or . to insert punctuation directly, :p picks one, :lisp evaluates an expression. Up/Down recalls previous inputs. :c clears, :o shows the buffer, :q quits, :h for help.")

	for {
		line, err := reader.ReadLine("ineb> ")
		if err != nil {
			if err == errInterrupt {
				fmt.Fprintln(out, "bye")
				return nil
			}
			if err == io.EOF {
				return nil
			}
			return err
		}
		line = strings.TrimSpace(line)
		if isQuit(line) {
			fmt.Fprintln(out, "bye")
			return nil
		}
		if line == ":lisp" || line == ":l" {
			quit, err := runLisp(reader, out, lispEnv)
			if err != nil {
				return err
			}
			if quit {
				fmt.Fprintln(out, "bye")
				return nil
			}
			continue
		}
		if expr, ok := lispInlineExpr(line); ok {
			if expr != "" {
				if err := evalLispLine(lispEnv, expr, out); err != nil {
					fmt.Fprintf(out, "lisp error: %v\n", err)
				}
			}
			continue
		}
		var opts []pick
		header := line
		switch line {
		case "":
			continue
		case ":c", ":clear":
			sentence.Reset()
			fmt.Fprintln(out, "cleared")
			continue
		case ":o", ":output":
			if sentence.Len() == 0 {
				fmt.Fprintln(out, "(empty)")
			} else {
				fmt.Fprintln(out, sentence.String())
			}
			continue
		case ":p", ":punct", ":punctuation":
			opts = punctuationPickerOptions()
			header = "punctuation"
		case ":h", ":help":
			fmt.Fprintln(out, "Enter ni3, ni, or nǐ for single characters; enter ni hao or nihao for compound pairs. Pick 1-5 to append, 0 to skip. Up/Down recalls previous lines, Left/Right moves the cursor. Type a mark such as ， or . to insert punctuation directly, :p opens a punctuation menu, and names like dot or comma work too. :lisp (+ 1 2) evaluates one expression; :lisp alone opens a Lisp editor where . returns here. Try (buffer), (append-buffer! \"！\"), (upper \"abc\"), or (pinyin \"ni hao\"). :c resets, :o prints the buffer.")
			continue
		default:
			if text, ok := directPunctuationText(line); ok {
				sentence.WriteString(text)
				fmt.Fprintf(out, "result: %s\n", sentence.String())
				continue
			}
			opts = optionsForLine(line)
		}
		if len(opts) == 0 {
			fmt.Fprintf(out, "no candidates for %q\n", line)
			continue
		}

		fmt.Fprintf(out, "%s:\n", header)
		for i, opt := range opts {
			fmt.Fprintf(out, "  %d. %s\n", i+1, opt.text)
		}

		choice, err := reader.ReadLineNoHistory(fmt.Sprintf("choose 1-%d (0 to skip): ", len(opts)))
		if err != nil {
			if err == errInterrupt {
				fmt.Fprintln(out, "bye")
				return nil
			}
			if err == io.EOF {
				return nil
			}
			return err
		}
		choice = strings.TrimSpace(choice)
		if isQuit(choice) {
			fmt.Fprintln(out, "bye")
			return nil
		}
		n, err := strconv.Atoi(choice)
		if err != nil || n < 0 || n > len(opts) {
			fmt.Fprintln(out, "invalid choice; nothing added")
			continue
		}
		if n == 0 {
			fmt.Fprintln(out, "skipped")
			continue
		}
		sentence.WriteString(opts[n-1].text)
		fmt.Fprintf(out, "result: %s\n", sentence.String())
	}
}

func topPick(line string) (string, bool) {
	opts := optionsForLine(line)
	if len(opts) == 0 {
		return "", false
	}
	return opts[0].text, true
}

func main() {
	if len(os.Args) > 1 {
		line := strings.Join(os.Args[1:], " ")
		if line == "-h" || line == "--help" {
			fmt.Println("usage: ineb [pinyin ...]")
			fmt.Println("with no arguments, starts the interactive REPL")
			return
		}
		pick, ok := topPick(line)
		if !ok {
			fmt.Fprintf(os.Stderr, "no candidates for %q\n", line)
			os.Exit(1)
		}
		fmt.Println(pick)
		return
	}
	if err := run(os.Stdin, os.Stdout); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
