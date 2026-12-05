package punctuation

import "testing"

func TestDirectText(t *testing.T) {
	cases := map[string]string{
		"，": "，",
		"。": "。",
		"、": "、",
		"？": "？",
		",": ",",
		".": ".",
	}
	for in, want := range cases {
		got, ok := DirectText(in)
		if !ok || got != want {
			t.Errorf("DirectText(%q) = %q, %v; want %q, true", in, got, ok, want)
		}
	}
	for _, in := range []string{"dot", "comma", "ni", "", "nihao"} {
		if _, ok := DirectText(in); ok {
			t.Errorf("DirectText(%q) unexpectedly succeeded", in)
		}
	}
}

func TestResolve(t *testing.T) {
	cases := map[string]string{
		"dot":      "。",
		"period":   "。",
		"comma":    "，",
		"question": "？",
		"bang":     "！",
	}
	for in, want := range cases {
		got, ok := Resolve(in)
		if !ok || got != want {
			t.Errorf("Resolve(%q) = %q, %v; want %q", in, got, ok, want)
		}
	}
	if _, ok := Resolve("ni"); ok {
		t.Error("Resolve(\"ni\") unexpectedly succeeded")
	}
}

func TestPickerTexts(t *testing.T) {
	texts := PickerTexts()
	if len(texts) < 2 || texts[0] != "，" || texts[1] != "。" {
		t.Fatalf("PickerTexts() = %v", texts)
	}
}
