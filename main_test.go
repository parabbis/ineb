package main

import (
	"bytes"
	"strings"
	"testing"
)

func TestNormalize(t *testing.T) {
	cases := map[string]string{
		"NI3":    "ni",
		"nǐ":     "ni",
		"zhōng":  "zhong",
		"zhong1": "zhong",
		"lǘ":     "lv",
		"lv3":    "lv",
		" lüe4 ": "lve",
	}
	for in, want := range cases {
		if got := normalize(in); got != want {
			t.Errorf("normalize(%q) = %q, want %q", in, got, want)
		}
	}
}

func TestCandidates(t *testing.T) {
	if got := []rune(candidates["ni"]); len(got) < 5 || got[0] != '你' {
		t.Fatalf("unexpected ni candidates: %q", candidates["ni"])
	}
	if got := []rune(candidates["hao"]); len(got) < 5 || got[0] != '好' {
		t.Fatalf("unexpected hao candidates: %q", candidates["hao"])
	}
}

func TestRunPickAndResult(t *testing.T) {
	in := strings.NewReader("ni3\n1\nhao\n1\n:q\n")
	var out bytes.Buffer
	if err := run(in, &out); err != nil {
		t.Fatal(err)
	}
	got := out.String()
	for _, want := range []string{"1. 你", "1. 好", "result: 你好"} {
		if !strings.Contains(got, want) {
			t.Errorf("output missing %q:\n%s", want, got)
		}
	}
}

func TestSyllablesFor(t *testing.T) {
	cases := map[string]string{
		"ni hao":   "ni/hao",
		"ni3 hao3": "ni/hao",
		"nihao":    "ni/hao",
		"zhong1":   "zhong",
	}
	for in, want := range cases {
		got := strings.Join(syllablesFor(in), "/")
		if got != want {
			t.Errorf("syllablesFor(%q) = %q, want %q", in, got, want)
		}
	}
}

func TestCompoundOptions(t *testing.T) {
	opts := optionsFor(syllablesFor("ni hao"))
	if len(opts) != 5 {
		t.Fatalf("got %d compound options, want 5", len(opts))
	}
	if opts[0].text != "你好" {
		t.Errorf("top compound = %q, want 你好", opts[0].text)
	}
	for _, opt := range opts {
		if len([]rune(opt.text)) != 2 {
			t.Errorf("option %q is not a pair", opt.text)
		}
	}
}

func TestRunCompound(t *testing.T) {
	in := strings.NewReader("ni hao\n1\nzhong guo\n1\n:q\n")
	var out bytes.Buffer
	if err := run(in, &out); err != nil {
		t.Fatal(err)
	}
	got := out.String()
	for _, want := range []string{"1. 你好", "1. 中国", "result: 你好中国"} {
		if !strings.Contains(got, want) {
			t.Errorf("output missing %q:\n%s", want, got)
		}
	}
}

func TestTopPick(t *testing.T) {
	cases := map[string]string{
		"ni":        "你",
		"ni hao":    "你好",
		"nihao":     "你好",
		"zhong guo": "中国",
	}
	for in, want := range cases {
		got, ok := topPick(in)
		if !ok || got != want {
			t.Errorf("topPick(%q) = %q, %v; want %q", in, got, ok, want)
		}
	}
	if _, ok := topPick("qqqq"); ok {
		t.Error("topPick(\"qqqq\") unexpectedly succeeded")
	}
}

func TestRunClearAndOutput(t *testing.T) {
	in := strings.NewReader("ni hao\n1\n:o\nhao\n1\n:o\n:c\n:o\n:q\n")
	var out bytes.Buffer
	if err := run(in, &out); err != nil {
		t.Fatal(err)
	}
	got := out.String()
	for _, want := range []string{"你好", "你", "cleared", "(empty)"} {
		if !strings.Contains(got, want) {
			t.Errorf("output missing %q:\n%s", want, got)
		}
	}
}
