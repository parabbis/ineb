package lisp

import (
	"bytes"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func stubPinyin(s string) (string, bool) {
	switch strings.TrimSpace(s) {
	case "ni hao":
		return "你好", true
	case "dot":
		return "。", true
	}
	return "", false
}

func newTestLisp() (*Env, *strings.Builder, *bytes.Buffer) {
	buf := &strings.Builder{}
	out := &bytes.Buffer{}
	return NewEnv(buf, out, stubPinyin), buf, out
}

func lispEval(t *testing.T, env *Env, src string) string {
	t.Helper()
	exprs, err := parseAll(src)
	if err != nil {
		t.Fatalf("parse(%q): %v", src, err)
	}
	result := nilValue
	for _, expr := range exprs {
		result, err = eval(expr, env)
		if err != nil {
			t.Fatalf("eval(%q): %v", src, err)
		}
	}
	return result.String()
}

func TestLispParser(t *testing.T) {
	env, _, _ := newTestLisp()
	cases := map[string]string{
		`(list 1 2 "a b" -3)`: `(1 2 a b -3)`,
		`(quote (a b))`:       `(a b)`,
		`'(a b)`:              `(a b)`,
		`(+ 1 2) ; trailing`:  `3`,
	}
	for src, want := range cases {
		if got := lispEval(t, env, src); got != want {
			t.Errorf("eval(%q) = %q, want %q", src, got, want)
		}
	}
	if _, err := parseAll(`(list 1`); err == nil {
		t.Error("expected error for unterminated list")
	}
	if _, err := parseAll(`"unterminated`); err == nil {
		t.Error("expected error for unterminated string")
	}
}

func TestLispArithmetic(t *testing.T) {
	env, _, _ := newTestLisp()
	cases := map[string]string{
		`(+ 1 2 3)`:  `6`,
		`(+)`:        `0`,
		`(- 10 3 2)`: `5`,
		`(- 5)`:      `-5`,
		`(* 2 3 4)`:  `24`,
		`(*)`:        `1`,
		`(/ 20 2 2)`: `5`,
		`(mod 7 3)`:  `1`,
		`(abs -4)`:   `4`,
		`(= 1 1 1)`:  `#t`,
		`(< 1 2 3)`:  `#t`,
		`(< 1 3 2)`:  `#f`,
		`(>= 3 2 2)`: `#t`,
		`(> 1 2)`:    `#f`,
	}
	for src, want := range cases {
		if got := lispEval(t, env, src); got != want {
			t.Errorf("eval(%q) = %q, want %q", src, got, want)
		}
	}
}

func TestLispStringOps(t *testing.T) {
	env, _, _ := newTestLisp()
	cases := map[string]string{
		`(concat "你" "好")`:              `你好`,
		`(strlen "你好")`:                 `2`,
		`(substr "abcdef" 1 4)`:         `bcd`,
		`(substr "你好世界" 1 3)`:           `好世`,
		`(replace "a-b-c" "-" "+")`:     `a+b-c`,
		`(replace-all "a-b-c" "-" "+")`: `a+b+c`,
		`(upper "aBc")`:                 `ABC`,
		`(lower "aBc")`:                 `abc`,
		`(trim "  hi  ")`:               `hi`,
		`(reverse "abc")`:               `cba`,
		`(reverse "你好")`:                `好你`,
		`(repeat "ab" 3)`:               `ababab`,
		`(contains? "你好世界" "世界")`:       `#t`,
		`(starts-with? "你好" "你")`:       `#t`,
		`(ends-with? "你好" "好")`:         `#t`,
		`(index-of "你好世界" "世界")`:        `2`,
		`(index-of "abc" "z")`:          `-1`,
		`(char-at "你好" 1)`:              `好`,
		`(split "a,b,c" ",")`:           `(a b c)`,
		`(join (list "a" "b") "-")`:     `a-b`,
		`(string->list "你好")`:           `(你 好)`,
		`(list->string (list "你" "好"))`: `你好`,
	}
	for src, want := range cases {
		if got := lispEval(t, env, src); got != want {
			t.Errorf("eval(%q) = %q, want %q", src, got, want)
		}
	}
}

func TestLispListOps(t *testing.T) {
	env, _, _ := newTestLisp()
	cases := map[string]string{
		`(list 1 2)`:                   `(1 2)`,
		`(cons 0 (list 1 2))`:          `(0 1 2)`,
		`(car (list 1 2))`:             `1`,
		`(cdr (list 1 2))`:             `(2)`,
		`(length (list 1 2 3))`:        `3`,
		`(append (list 1) (list 2 3))`: `(1 2 3)`,
		`(nth (list "a" "b") 1)`:       `b`,
		`(null? (list))`:               `#t`,
		`(null? (list 1))`:             `#f`,
		`(string? "x")`:                `#t`,
		`(number? 1)`:                  `#t`,
		`(list? (list))`:               `#t`,
		`(eq? "a" "a")`:                `#t`,
		`(eq? 1 2)`:                    `#f`,
	}
	for src, want := range cases {
		if got := lispEval(t, env, src); got != want {
			t.Errorf("eval(%q) = %q, want %q", src, got, want)
		}
	}
}

func TestLispControlFlow(t *testing.T) {
	env, _, _ := newTestLisp()
	cases := map[string]string{
		`(if #t "yes" "no")`: `yes`,
		`(if #f "yes" "no")`: `no`,
		`(if #f "yes")`:      `()`,
		`(when #t 1 2)`:      `2`,
		`(unless #f 7)`:      `7`,
		`(cond ((= 1 2) "a") ((= 2 2) "b") (else "c"))`: `b`,
		`(let ((x 2) (y 3)) (+ (* x y) 1))`:             `7`,
		`(begin (define z 5) (+ z 1))`:                  `6`,
		`(and #t #t)`:                                   `#t`,
		`(and #t #f)`:                                   `#f`,
		`(or #f 3)`:                                     `3`,
		`(not #f)`:                                      `#t`,
	}
	for src, want := range cases {
		if got := lispEval(t, env, src); got != want {
			t.Errorf("eval(%q) = %q, want %q", src, got, want)
		}
	}
}

func TestLispLambdaAndRecursion(t *testing.T) {
	env, _, _ := newTestLisp()
	cases := map[string]string{
		`(define (fact n) (if (= n 0) 1 (* n (fact (- n 1))))) (fact 5)`:                     `120`,
		`((lambda (x) (+ x 1)) 4)`:                                                           `5`,
		`(define x 1) (set! x 9) x`:                                                          `9`,
		`(define (make-adder n) (lambda (x) (+ x n))) (define add5 (make-adder 5)) (add5 3)`: `8`,
	}
	for src, want := range cases {
		if got := lispEval(t, env, src); got != want {
			t.Errorf("eval(%q) = %q, want %q", src, got, want)
		}
	}
}

func TestLispBuffer(t *testing.T) {
	env, buf, _ := newTestLisp()
	if got := lispEval(t, env, `(append-buffer! "你好")`); got != `你好` {
		t.Errorf("append-buffer! result = %q", got)
	}
	if got := lispEval(t, env, `(buffer)`); got != `你好` {
		t.Errorf("buffer = %q, want 你好", got)
	}
	if got := lispEval(t, env, `(set-buffer! "世界")`); got != `世界` {
		t.Errorf("set-buffer! result = %q", got)
	}
	if buf.String() != "世界" {
		t.Errorf("underlying buffer = %q, want 世界", buf.String())
	}
	if got := lispEval(t, env, `(clear-buffer!)`); got != `()` {
		t.Errorf("clear-buffer! result = %q", got)
	}
	if buf.Len() != 0 {
		t.Errorf("buffer not cleared: %q", buf.String())
	}
}

func TestLispPinyinBuiltin(t *testing.T) {
	env, _, _ := newTestLisp()
	if got := lispEval(t, env, `(pinyin "ni hao")`); got != `你好` {
		t.Errorf("pinyin = %q, want 你好", got)
	}
	if got := lispEval(t, env, `(pinyin "dot")`); got != `。` {
		t.Errorf("pinyin = %q, want 。", got)
	}
}

func evalLineError(env *Env, src string) error {
	exprs, err := parseAll(src)
	if err != nil {
		return err
	}
	for _, expr := range exprs {
		if _, err := eval(expr, env); err != nil {
			return err
		}
	}
	return nil
}

func TestLoadAndRunRecipe(t *testing.T) {
	path := filepath.Join(t.TempDir(), "greet.il")
	src := `(append-buffer! "你好") (append-buffer! "！")`
	if err := os.WriteFile(path, []byte(src), 0o600); err != nil {
		t.Fatal(err)
	}
	env, buf, _ := newTestLisp()

	load := fmt.Sprintf(`(load! %q greet)`, path)
	if got := lispEval(t, env, load); got != "greet" {
		t.Errorf("load! = %q, want greet", got)
	}
	if buf.Len() != 0 {
		t.Errorf("load! executed the recipe: buffer = %q", buf.String())
	}
	if got := lispEval(t, env, `(run! greet)`); got != "你好！" {
		t.Errorf("first run! = %q, want 你好！", got)
	}
	if got := lispEval(t, env, `(run! "greet")`); got != "你好！你好！" {
		t.Errorf("second run! = %q, want 你好！你好！", got)
	}
	if got := buf.String(); got != "你好！你好！" {
		t.Errorf("buffer = %q, want 你好！你好！", got)
	}
}

func TestRunRecipeInsideFunction(t *testing.T) {
	path := filepath.Join(t.TempDir(), "greet.il")
	if err := os.WriteFile(path, []byte(`(append-buffer! "你好")`), 0o600); err != nil {
		t.Fatal(err)
	}
	env, _, _ := newTestLisp()
	lispEval(t, env, fmt.Sprintf(`(load! %q greet)`, path))
	lispEval(t, env, `(define (call-greet) (run! greet))`)
	if got := lispEval(t, env, `(call-greet)`); got != "你好" {
		t.Errorf("call-greet = %q, want 你好", got)
	}
}

func TestLoadRecipeDefaultsToIlExtension(t *testing.T) {
	path := filepath.Join(t.TempDir(), "mark.il")
	if err := os.WriteFile(path, []byte(`(append-buffer! "。")`), 0o600); err != nil {
		t.Fatal(err)
	}
	env, _, _ := newTestLisp()
	withoutExt := strings.TrimSuffix(path, ".il")
	lispEval(t, env, fmt.Sprintf(`(load! %q mark)`, withoutExt))
	if got := lispEval(t, env, `(run! mark)`); got != "。" {
		t.Errorf("run! = %q, want 。", got)
	}
}

func TestRecipeErrors(t *testing.T) {
	env, _, _ := newTestLisp()
	for _, src := range []string{
		`(load! "/no/such/recipe.il" missing)`,
		`(run! unknown)`,
		`(run! 1)`,
		`(load! "x.il")`,
	} {
		if err := evalLineError(env, src); err == nil {
			t.Errorf("eval(%q) unexpectedly succeeded", src)
		}
	}
}

func TestLispErrors(t *testing.T) {
	env, _, _ := newTestLisp()
	for _, src := range []string{`(undefined-name 1)`, `(car 1)`, `(/ 1 0)`, `(if #t)`, `(lambda 1 2)`} {
		exprs, err := parseAll(src)
		if err != nil {
			t.Fatalf("parse(%q): %v", src, err)
		}
		if _, err := eval(exprs[0], env); err == nil {
			t.Errorf("eval(%q) unexpectedly succeeded", src)
		}
	}
}
