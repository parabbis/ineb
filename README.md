# ineb

A small terminal REPL that turns pinyin into Chinese characters. Type a syllable
and pick from the five most frequent characters, or type several syllables to get
five ranked compound candidates. An embedded Lisp lets you run textual algorithms
on the built sentence.

## Run

```sh
go run ./cmd/ineb
```

Or build a binary:

```sh
go build -o ineb ./cmd/ineb
./ineb
```

## Command line

Pass pinyin as arguments to print the best match directly, without entering the
REPL:

```sh
go run ./cmd/ineb "ni"
你
go run ./cmd/ineb "ni hao"
你好
go run ./cmd/ineb "zhong" "guo"
中国
```

With no arguments, the interactive REPL starts.

## Usage

```
ineb> ni3
  1. 你
  2. 尼
  3. 妮
  4. 泥
  5. 逆
choose 1-5 (0 to skip): 1
result: 你
ineb> hao
  1. 好
  ...
choose 1-5 (0 to skip): 1
result: 你好
ineb> ，
result: 你好，
ineb> :p
  1. ，
  2. 。
  ...
choose 1-30 (0 to skip): 2
result: 你好，。
ineb> :lisp (append-buffer! "！")
你好，。！
ineb> :o
你好，。！
ineb> :c
cleared
```

Inputs accept tone marks (`nǐ`), tone numbers (`ni3`), plain pinyin (`ni`), and
compact multi-syllable input (`nihao` as well as `ni hao`). Picking a number
appends the character or whole compound to the running buffer.

## Line editing

In an interactive terminal, Up and Down browse previously entered lines (the
pinyin and Lisp prompts share one history), so you can re-run a pinyin input
instead of retyping it. Left/Right move the cursor, Home/End jump to the line
ends, Backspace and Delete edit, Ctrl+U clears the line, Ctrl+C quits, and Ctrl+D
on an empty line exits. When input is piped, the REPL falls back to plain line
reading.

## Punctuation

Punctuation can be added to the buffer in three ways:

1. Type a mark directly — it is appended immediately, with no number to pick:

   ```
   ineb> ni hao
     1. 你好
   choose 1-5 (0 to skip): 1
   result: 你好
   ineb> ，
   result: 你好，
   ineb> 。
   result: 你好，。
   ```

2. Type `:p` (or `:punct`, `:punctuation`) to open a numbered punctuation menu
   with commas, full stops, question marks, quotes, brackets and ASCII marks,
   then pick a number as usual.

3. Type a friendly name such as `dot`, `period`, `comma`, `question`, `bang`,
   `ellipsis`, `dash`, `quote` or `paren` — it resolves to the matching mark and
   goes through the normal pick flow. This also works without the REPL:

   ```sh
   go run ./cmd/ineb "dot"
   。
   ```

Commands:

| Command | Action |
| --- | --- |
| `:o`, `:output` | print the current buffer |
| `:c`, `:clear` | clear the buffer |
| `:p`, `:punct`, `:punctuation` | pick punctuation from a menu |
| `:lisp <expr>`, `:l <expr>` | evaluate one Lisp expression |
| `:lisp`, `:l` | open the Lisp editor (`.` returns to pinyin mode) |
| `:h`, `:help` | show help |
| `:q`, `:quit` | exit |

## Embedded Lisp

A small Lisp is available for textual algorithms. It shares the sentence buffer
with the pinyin side, so you can build text by picking hanzi and then transform
it programmatically. Recipes saved as `.il` files can be loaded with
`(load! "path.il" name)` and replayed with `(run! name)`. See `docs/LISP.md`
for the full language reference and recipe examples.

Evaluate a single expression inline, or open the Lisp editor with a bare `:lisp`
(one expression per line, `.` to return):

```
ineb> :lisp (+ 1 2)
3
ineb> :lisp (upper "abc")
ABC
ineb> :lisp
lisp> (define (shout s) (concat (upper s) "！"))
<lambda>
lisp> (shout "hello")
HELLO！
lisp> .
ineb>
```

Supported values are numbers, strings, symbols, booleans (`#t` / `#f`), `nil`
and lists. Special forms: `quote` (also `'`), `if`, `when`, `unless`, `cond`,
`define`, `lambda`, `let`, `set!`, `begin`, `and`, `or`.

Built-ins:

| Area | Functions |
| --- | --- |
| Arithmetic | `+`, `-`, `*`, `/`, `mod`, `abs`, `=`, `<`, `>`, `<=`, `>=` |
| Strings | `concat`, `str`, `strlen`, `substr`, `replace`, `replace-all`, `upper`, `lower`, `trim`, `reverse`, `repeat`, `contains?`, `starts-with?`, `ends-with?`, `index-of`, `char-at`, `split`, `join`, `string->list`, `list->string` |
| Lists | `list`, `cons`, `car`, `cdr`, `length`, `append`, `nth`, `null?` |
| Predicates | `string?`, `number?`, `list?`, `symbol?`, `boolean?`, `function?`, `eq?`, `not` |
| Buffer | `buffer`, `set-buffer!`, `append-buffer!`, `clear-buffer!` |
| Other | `print`, `pinyin` |

Buffer examples:

```
ineb> ni hao
  1. 你好
choose 1-5 (0 to skip): 1
result: 你好
ineb> :lisp (replace (buffer) "好" "世界")
你好世界
ineb> :lisp (pinyin "zhong guo")
中国
ineb> :lisp (append-buffer! (pinyin "zhong guo"))
你好中国
```

`pinyin` runs the same pinyin-to-hanzi lookup as the rest of the REPL, including
punctuation names, so Lisp programs can generate text from pinyin directly.

## Project layout

```
cmd/ineb/            entry point and CLI argument handling
internal/repl/       REPL loop, commands and prompt glue
internal/pinyin/     pinyin normalization and candidate lookup
internal/punctuation/ marks, aliases and the punctuation picker
internal/lisp/       embedded interpreter and built-ins
internal/term/       terminal line reader with history (Linux) and fallback
docs/LISP.md         full Lisp reference
recipes/             example .il recipe files
```

Dictionaries are embedded in Go source, so the binary has no runtime downloads
or external dependencies. `internal/pinyin/dictionary.go` holds the five most
frequent single hanzi for each syllable; `internal/pinyin/words.go` holds 13,000
frequent 2–4 character words. For multi-syllable input, all combinations of the
per-syllable candidates are scored against the word-frequency table and the top
five are shown. `internal/lisp/lisp.go` contains the interpreter and its
string/buffer primitives.

See `NOTICE` for data attribution. The code is MIT licensed; the embedded data
is derived from CC BY-SA 4.0 sources.
