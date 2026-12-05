package pinyin

import (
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
		if got := Normalize(in); got != want {
			t.Errorf("Normalize(%q) = %q, want %q", in, got, want)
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

func TestSyllablesFor(t *testing.T) {
	cases := map[string]string{
		"ni hao":   "ni/hao",
		"ni3 hao3": "ni/hao",
		"nihao":    "ni/hao",
		"zhong1":   "zhong",
	}
	for in, want := range cases {
		got := strings.Join(SyllablesFor(in), "/")
		if got != want {
			t.Errorf("SyllablesFor(%q) = %q, want %q", in, got, want)
		}
	}
}

func TestCompoundOptions(t *testing.T) {
	opts := Options(SyllablesFor("ni hao"))
	if len(opts) != 5 {
		t.Fatalf("got %d compound options, want 5", len(opts))
	}
	if opts[0].Text != "你好" {
		t.Errorf("top compound = %q, want 你好", opts[0].Text)
	}
	for _, opt := range opts {
		if len([]rune(opt.Text)) != 2 {
			t.Errorf("option %q is not a pair", opt.Text)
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
		got, ok := TopPick(in)
		if !ok || got != want {
			t.Errorf("TopPick(%q) = %q, %v; want %q", in, got, ok, want)
		}
	}
	if _, ok := TopPick("qqqq"); ok {
		t.Error("TopPick(\"qqqq\") unexpectedly succeeded")
	}
}
