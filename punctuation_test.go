package main

import (
	"bytes"
	"strings"
	"testing"
)

func TestDirectPunctuationText(t *testing.T) {
	cases := map[string]string{
		"，": "，",
		"。": "。",
		"、": "、",
		"？": "？",
		",": ",",
		".": ".",
	}
	for in, want := range cases {
		got, ok := directPunctuationText(in)
		if !ok || got != want {
			t.Errorf("directPunctuationText(%q) = %q, %v; want %q, true", in, got, ok, want)
		}
	}
	for _, in := range []string{"dot", "comma", "ni", "", "nihao"} {
		if _, ok := directPunctuationText(in); ok {
			t.Errorf("directPunctuationText(%q) unexpectedly succeeded", in)
		}
	}
}

func TestPunctuationOptions(t *testing.T) {
	cases := map[string]string{
		"dot":      "。",
		"period":   "。",
		"comma":    "，",
		"question": "？",
		"bang":     "！",
	}
	for in, want := range cases {
		opts := punctuationOptions(in)
		if len(opts) != 1 || opts[0].text != want {
			t.Errorf("punctuationOptions(%q) = %v; want one pick of %q", in, opts, want)
		}
	}
	if opts := punctuationOptions("ni"); len(opts) != 0 {
		t.Errorf("punctuationOptions(\"ni\") = %v; want none", opts)
	}
}

func TestTopPickPunctuation(t *testing.T) {
	cases := map[string]string{
		"dot":   "。",
		"comma": "，",
		"？":     "？",
	}
	for in, want := range cases {
		got, ok := topPick(in)
		if !ok || got != want {
			t.Errorf("topPick(%q) = %q, %v; want %q", in, got, ok, want)
		}
	}
}

func TestRunDirectPunctuation(t *testing.T) {
	in := strings.NewReader("ni3\n1\n，\nhao\n1\n。\n:o\n:q\n")
	var out bytes.Buffer
	if err := run(in, &out); err != nil {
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
	if err := run(in, &out); err != nil {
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
	if err := run(in, &out); err != nil {
		t.Fatal(err)
	}
	got := out.String()
	if !strings.Contains(got, "result: 。你") {
		t.Errorf("output missing expected sentence:\n%s", got)
	}
}
