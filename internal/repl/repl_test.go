package repl

import (
	"bytes"
	"strings"
	"testing"
)

func TestRunPickAndResult(t *testing.T) {
	in := strings.NewReader("ni3\n1\nhao\n1\n:q\n")
	var out bytes.Buffer
	if err := Run(in, &out); err != nil {
		t.Fatal(err)
	}
	got := out.String()
	for _, want := range []string{"1. 你", "1. 好", "result: 你好"} {
		if !strings.Contains(got, want) {
			t.Errorf("output missing %q:\n%s", want, got)
		}
	}
}

func TestRunCompound(t *testing.T) {
	in := strings.NewReader("ni hao\n1\nzhong guo\n1\n:q\n")
	var out bytes.Buffer
	if err := Run(in, &out); err != nil {
		t.Fatal(err)
	}
	got := out.String()
	for _, want := range []string{"1. 你好", "1. 中国", "result: 你好中国"} {
		if !strings.Contains(got, want) {
			t.Errorf("output missing %q:\n%s", want, got)
		}
	}
}

func TestRunClearAndOutput(t *testing.T) {
	in := strings.NewReader("ni hao\n1\n:o\nhao\n1\n:o\n:c\n:o\n:q\n")
	var out bytes.Buffer
	if err := Run(in, &out); err != nil {
		t.Fatal(err)
	}
	got := out.String()
	for _, want := range []string{"你好", "你", "cleared", "(empty)"} {
		if !strings.Contains(got, want) {
			t.Errorf("output missing %q:\n%s", want, got)
		}
	}
}

func TestTopPickPunctuation(t *testing.T) {
	cases := map[string]string{
		"dot":   "。",
		"comma": "，",
		"？":     "？",
	}
	for in, want := range cases {
		got, ok := TopPick(in)
		if !ok || got != want {
			t.Errorf("TopPick(%q) = %q, %v; want %q", in, got, ok, want)
		}
	}
}

func TestRunDirectPunctuation(t *testing.T) {
	in := strings.NewReader("ni3\n1\n，\nhao\n1\n。\n:o\n:q\n")
	var out bytes.Buffer
	if err := Run(in, &out); err != nil {
		t.Fatal(err)
	}
	got := out.String()
	if !strings.Contains(got, "result: 你，好。") {
		t.Errorf("output missing expected sentence:\n%s", got)
	}
}

func TestRunPunctuationPicker(t *testing.T) {
	in := strings.NewReader(":p\n1\n:p\n2\n:o\n:q\n")
	var out bytes.Buffer
	if err := Run(in, &out); err != nil {
		t.Fatal(err)
	}
	got := out.String()
	for _, want := range []string{"punctuation:", "1. ，", "2. 。", "result: ，。"} {
		if !strings.Contains(got, want) {
			t.Errorf("output missing %q:\n%s", want, got)
		}
	}
}

func TestRunPunctuationAlias(t *testing.T) {
	in := strings.NewReader("dot\n1\nnǐ\n1\n:o\n:q\n")
	var out bytes.Buffer
	if err := Run(in, &out); err != nil {
		t.Fatal(err)
	}
	got := out.String()
	if !strings.Contains(got, "result: 。你") {
		t.Errorf("output missing expected sentence:\n%s", got)
	}
}

func TestRunLispIntegration(t *testing.T) {
	in := strings.NewReader(":lisp (+ 1 2)\n:lisp (append-buffer! \"你好\")\n:lisp\n(buffer)\n.\n:o\n:q\n")
	var out bytes.Buffer
	if err := Run(in, &out); err != nil {
		t.Fatal(err)
	}
	got := out.String()
	for _, want := range []string{"ineb> 3", "ineb> 你好", "lisp> enter expressions", "lisp> 你好"} {
		if !strings.Contains(got, want) {
			t.Errorf("output missing %q:\n%s", want, got)
		}
	}
}
