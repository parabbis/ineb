package repl

import (
	"fmt"
	"io"
	"strconv"
	"strings"

	"ineb/internal/lisp"
	"ineb/internal/pinyin"
	"ineb/internal/punctuation"
	"ineb/internal/term"
)

func optionsForLine(line string) []pinyin.Pick {
	if text, ok := punctuation.Resolve(line); ok {
		return []pinyin.Pick{{Text: text}}
	}
	return pinyin.Options(pinyin.SyllablesFor(line))
}

func pickerOptions() []pinyin.Pick {
	texts := punctuation.PickerTexts()
	opts := make([]pinyin.Pick, len(texts))
	for i, text := range texts {
		opts[i] = pinyin.Pick{Text: text, Order: i}
	}
	return opts
}

func TopPick(line string) (string, bool) {
	opts := optionsForLine(line)
	if len(opts) == 0 {
		return "", false
	}
	return opts[0].Text, true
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

func readFailed(err error, out io.Writer) bool {
	if err == term.ErrInterrupt {
		fmt.Fprintln(out, "bye")
		return true
	}
	return err == io.EOF
}

func runLisp(reader term.Reader, out io.Writer, env *lisp.Env) (bool, error) {
	fmt.Fprintln(out, "lisp> enter expressions, . to return to pinyin mode")
	for {
		line, err := reader.ReadLine("lisp> ")
		if err != nil {
			if err == term.ErrInterrupt {
				return true, nil
			}
			if err == io.EOF {
				return false, nil
			}
			return false, err
		}
		line = strings.TrimSpace(line)
		if line == "" {
			continue
		}
		if line == "." || line == ":done" {
			return false, nil
		}
		if isQuit(line) {
			return true, nil
		}
		if err := lisp.EvalLine(env, line, out); err != nil {
			fmt.Fprintf(out, "lisp error: %v\n", err)
		}
	}
}

func Run(in io.Reader, out io.Writer) error {
	reader := term.NewReader(in, out)
	defer reader.Close()
	var sentence strings.Builder
	env := lisp.NewEnv(&sentence, out, TopPick)

	fmt.Fprintln(out, "ineb> type a syllable (ni3) or several (ni hao) for compound picks. Type a mark such as ， or . to insert punctuation directly, :p picks one, :lisp evaluates an expression. Up/Down recalls previous inputs. :c clears, :o shows the buffer, :q quits, :h for help.")

	for {
		line, err := reader.ReadLine("ineb> ")
		if err != nil {
			if readFailed(err, out) {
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
			quit, err := runLisp(reader, out, env)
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
				if err := lisp.EvalLine(env, expr, out); err != nil {
					fmt.Fprintf(out, "lisp error: %v\n", err)
				}
			}
			continue
		}

		var opts []pinyin.Pick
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
			opts = pickerOptions()
			header = "punctuation"
		case ":h", ":help":
			fmt.Fprintln(out, "Enter ni3, ni, or nǐ for single characters; enter ni hao or nihao for compound pairs. Pick 1-5 to append, 0 to skip. Up/Down recalls previous lines, Left/Right moves the cursor. Type a mark such as ， or . to insert punctuation directly, :p opens a punctuation menu, and names like dot or comma work too. :lisp (+ 1 2) evaluates one expression; :lisp alone opens a Lisp editor where . returns here. Try (buffer), (append-buffer! \"！\"), (upper \"abc\"), or (pinyin \"ni hao\"). :c resets, :o prints the buffer.")
			continue
		default:
			if text, ok := punctuation.DirectText(line); ok {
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
			fmt.Fprintf(out, "  %d. %s\n", i+1, opt.Text)
		}

		choice, err := reader.ReadLineNoHistory(fmt.Sprintf("choose 1-%d (0 to skip): ", len(opts)))
		if err != nil {
			if readFailed(err, out) {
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
		sentence.WriteString(opts[n-1].Text)
		fmt.Fprintf(out, "result: %s\n", sentence.String())
	}
}
