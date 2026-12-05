# Lisp mode

`ineb` includes a small Lisp interpreter for textual algorithms. It is embedded
in the REPL and shares the sentence buffer with pinyin input, so you can type
hanzi normally and then inspect or transform the result with Lisp.

See `../README.md` for the general REPL tour.

## Entering and leaving

| Input | Effect |
| --- | --- |
| `:lisp (+ 1 2)` or `:l (+ 1 2)` | evaluate one expression inline and print its result |
| `:lisp` or `:l` (alone) | open the Lisp editor |
| `lisp> .` or `lisp> :done` | return to the `ineb>` prompt |
| `:q` / `:quit` inside Lisp mode | exit the whole REPL |

The Lisp editor reads one or more expressions per line and prints the value of
the last one. Variables and functions defined there stay available until the
REPL exits; the same environment is used by inline `:lisp` calls.

```
ineb> :lisp (+ 1 2)
3
ineb> :lisp
lisp> (define (shout s) (concat (upper s) "！"))
<lambda>
lisp> (shout "hello")
HELLO！
lisp> .
ineb> :lisp (shout "bye")
BYE！
```

Up/Down browse the shared input history in both prompts (numeric choice lines
are not recorded). Left/Right, Home/End, Backspace/Delete and Ctrl+U work as in
the main prompt. See the "Line editing" section of `README.md`.

## Values and syntax

| Type | Examples | Notes |
| --- | --- | --- |
| Number | `42`, `-3` | integers only |
| String | `"hello"`, `"你好"` | UTF-8; supports `\"`, `\\`, `\n`, `\t`, `\r` |
| Symbol | `x`, `+`, `concat` | names of variables and functions |
| Boolean | `#t`, `#f` | written as symbols, bound in the global environment |
| Nil | `()` | returned by `car`, `cdr` and `nth` for empty/out-of-range lists |
| List | `(1 2 3)`, `(list "a" "b")`, `()` | also used to call functions; `(list)` prints as `()` |
| Function | `<builtin ...>`, `<lambda>` | built-ins and closures |

- A form `(f a b)` calls `f` with the evaluated arguments `a` and `b`.
- `'x` is shorthand for `(quote x)`; `'(a b)` yields the list `(a b)` without
  evaluating its elements.
- `; text to end of line` is a comment.
- Only `#f` and `()` are false. `0`, `""` and empty lists created by `(list)`
  are true — note that `(null? (list))` is `#t`, but the list itself is truthy.

## Special forms

| Form | Description |
| --- | --- |
| `(quote x)` / `'x` | return `x` unevaluated |
| `(if test then [else])` | evaluate `then` when `test` is truthy, otherwise `else` (or nil) |
| `(when test body...)` | evaluate `body...` when `test` is truthy |
| `(unless test body...)` | evaluate `body...` when `test` is false |
| `(cond (test body...) ... [else body...])` | first matching branch; `else` always matches |
| `(define name expr)` | bind `name` in the current environment |
| `(define (name params...) body...)` | define a function (equivalent to a lambda) |
| `(lambda (params...) body...)` | create an anonymous function |
| `(let ((name expr) ...) body...)` | evaluate bindings in the outer environment, then `body...` in a new scope |
| `(set! name expr)` | assign to an existing binding in the current or an enclosing scope |
| `(begin expr...)` | evaluate in order and return the last value |
| `(and expr...)` | short-circuit; return the first false value or the last value |
| `(or expr...)` | short-circuit; return the first truthy value or nil |
| `(load! path name)` | parse a `.il` file and store its forms under `name` without running them; returns `name` |
| `(run! name)` | evaluate a stored recipe's forms in order and return the last value |

`let` is parallel: binding expressions cannot see each other. Use nested
`let`s or `set!` when a binding depends on an earlier one.

Functions are closures: `(define (make-adder n) (lambda (x) (+ x n)))` captures
`n` in the returned function. Recursion works because a `define`d function is
bound before its body runs.

## Built-ins

### Arithmetic and comparison

| Function | Description |
| --- | --- |
| `(+ n...)` | sum; `0` with no arguments |
| `(- n [n...])` | negate one argument, or subtract the rest from the first |
| `(* n...)` | product; `1` with no arguments |
| `(/ n [n...])` | integer division from left to right; division by zero is an error |
| `(mod a b)` | remainder; `b` must be non-zero |
| `(abs n)` | absolute value |
| `(= a b [more...])`, `(< ...)`, `(> ...)`, `(<= ...)`, `(>= ...)` | chain comparisons; need at least two numbers |

### Strings

All indices are rune-based, so they count Chinese characters rather than bytes.

| Function | Description |
| --- | --- |
| `(concat x...)` | stringify and join all arguments |
| `(str x)` | string representation of one value |
| `(strlen s)` | number of runes |
| `(substr s start [end])` | slice by rune index; out-of-range indices are clamped |
| `(replace s old new)` | replace the first occurrence of `old` |
| `(replace-all s old new)` | replace every occurrence of `old` |
| `(upper s)`, `(lower s)` | case conversion |
| `(trim s)` | strip leading/trailing whitespace |
| `(reverse s)` | reverse the runes of a string (strings only) |
| `(repeat s n)` | concatenate `s` `n` times; negative `n` gives `""` |
| `(contains? s sub)` | whether `sub` occurs in `s` |
| `(starts-with? s prefix)`, `(ends-with? s suffix)` | prefix/suffix checks |
| `(index-of s sub)` | rune index of the first match, or `-1` |
| `(char-at s i)` | one-rune string at index `i`; out of range is an error |
| `(split s sep)` | list of strings; an empty `sep` splits into individual runes |
| `(join list sep)` | join a list of values with `sep` |
| `(string->list s)` | list of one-rune strings |
| `(list->string list)` | concatenate a list of values into a string |

### Lists

| Function | Description |
| --- | --- |
| `(list x...)` | build a list |
| `(cons x y)` | prepend `x` to list `y`; if `y` is not a list, make a two-element list |
| `(car list)` | first element, or nil for an empty list |
| `(cdr list)` | remaining elements as a list, or nil for an empty list |
| `(length x)` | element count for a list, rune count for a string, `0` for nil |
| `(append list...)` | concatenate lists |
| `(nth list i)` | element at `i`, or nil when out of range |

### Predicates

| Function | Description |
| --- | --- |
| `(string? x)`, `(number? x)`, `(list? x)`, `(symbol? x)`, `(boolean? x)`, `(function? x)` | type checks |
| `(null? x)` | `#t` for nil and the empty list |
| `(not x)` | negate truthiness |
| `(eq? a b)` | equality for numbers, strings, symbols and booleans; other values compare by printed form |

### Buffer

The buffer is the sentence shown by `:o` and built by pinyin picks. These are
the only functions that change it; the string functions above return new values
and leave the buffer alone.

| Function | Description |
| --- | --- |
| `(buffer)` | current text as a string |
| `(append-buffer! s)` | append `s` and return the resulting buffer text |
| `(set-buffer! s)` | replace the buffer with `s` and return `s` |
| `(clear-buffer!)` | empty the buffer; returns nil |

### Other

| Function | Description |
| --- | --- |
| `(print x...)` | write the values to the REPL output separated by spaces; returns the last value |
| `(pinyin s)` | top pinyin match for `s`, including punctuation names, or nil when there is none |

`pinyin` uses the same lookup as the rest of the REPL, including tone marks,
tone numbers, compact syllables, compound words and punctuation aliases:

```
lisp> (pinyin "ni hao")
你好
lisp> (pinyin "dot")
。
lisp> (pinyin "zhong guo")
中国
```

## Recipes

Each recipe is independent; run `:c` between them to reset the buffer.

Append a punctuation mark generated from its name:

```
ineb> ni hao
  1. 你好
choose 1-5 (0 to skip): 1
result: 你好
ineb> :lisp (append-buffer! (pinyin "dot"))
你好。
```

Transform the buffer without changing it:

```
ineb> :lisp (replace (buffer) "好" "世界")
你好世界
ineb> :lisp (buffer)
你好
```

Define a helper that appends a translated word followed by a mark:

```
ineb> :lisp
lisp> (define (say! p mark) (append-buffer! (concat (pinyin p) mark)))
<lambda>
lisp> (say! "zhong guo" "。")
你好中国。
lisp> .
```

A recursive textual algorithm:

```
ineb> :lisp
lisp> (define (repeat-text n s) (if (= n 0) "" (concat s (repeat-text (- n 1) s))))
<lambda>
lisp> (repeat-text 3 "哈")
哈哈哈
lisp> .
```

Branching and list processing:

```
ineb> :lisp
lisp> (define (label n) (cond ((< n 0) "负") ((= n 0) "零") (else "正")))
<lambda>
lisp> (label -2)
负
lisp> (car (split "你好,世界" ","))
你好
lisp> (join (string->list "abc") "-")
a-b-c
lisp> .
```

## Recipe files (`.il`)

A recipe is a plain text file of Lisp expressions — one or more forms, with no
wrapper. Create one anywhere and load it with `load!`, giving it a name to run
later:

```
ineb> :lisp (load! "recipes/greet.il" greet)
greet
ineb> :lisp (run! greet)
你好。
```

`load!` only parses and stores the forms; `run!` evaluates them in the current
environment each time it is called, so running a recipe twice applies its
effects twice:

```
ineb> :lisp (run! greet)
你好。你好。
```

The recipe name can be a bare symbol (`greet`) or a string (`"greet"`). Both
`load!` and `run!` accept either form:

```
ineb> :lisp (load! "recipes/greet.il" "greet")
greet
ineb> :lisp (run! "greet")
你好。
```

Path handling:

- Paths are relative to the current working directory; absolute paths work too.
- A path without an extension gets `.il` appended, so `(load! "greet" greet)`
  tries `greet.il`.
- A bare filename that is not found is also looked up under `recipes/`, so a
  file at `recipes/greet.il` can be loaded with just `(load! "greet" greet)`.

Loaded recipes live only for the current REPL session. They are shared by the
`ineb>` and `lisp>` prompts and by nested scopes, so a function can call one:

```
ineb> :lisp
lisp> (define (again) (run! greet))
<lambda>
lisp> (again)
你好。你好。你好。
lisp> .
```

A missing file, a parse error, an unknown recipe name, or wrong argument counts
are reported as `lisp error: ...` and leave earlier recipes untouched. The
sample at `recipes/greet.il` shows the file format.

## Errors and exit status

Errors are printed as `lisp error: <message>` and do not exit the REPL. The
first failing expression stops evaluation of that line; definitions made earlier
on the same line remain in effect. Common errors include unbound symbols, wrong
argument counts, wrong types, division by zero and out-of-range `char-at`.

Ctrl+C quits the REPL and Ctrl+D on an empty line exits it, just as in the main
prompt.

## Implementation

The interpreter lives in `internal/lisp/lisp.go`: `tokenize`/`parseAll` read
expressions, `eval`/`evalSpecial`/`apply` implement evaluation, and `NewEnv`
registers the built-ins with closures over the sentence buffer, the REPL output
and a pinyin lookup supplied by `internal/repl`. There are no external
dependencies; tests are in `internal/lisp/lisp_test.go`.
