package main

import "strings"

// punctuationMark is one entry in the punctuation picker.
type punctuationMark struct {
	name string
	text string
}

// punctuationMarks is the ordered list shown by the :p command. Comma and full
// stop come first since they are by far the most common marks.
var punctuationMarks = []punctuationMark{
	{"comma", "，"},
	{"full stop", "。"},
	{"enumeration comma", "、"},
	{"semicolon", "；"},
	{"colon", "："},
	{"question mark", "？"},
	{"exclamation mark", "！"},
	{"ellipsis", "……"},
	{"dash", "——"},
	{"middle dot", "·"},
	{"left quote", "“"},
	{"right quote", "”"},
	{"left single quote", "‘"},
	{"right single quote", "’"},
	{"left parenthesis", "（"},
	{"right parenthesis", "）"},
	{"left bracket", "【"},
	{"right bracket", "】"},
	{"left angle bracket", "《"},
	{"right angle bracket", "》"},
	{"ascii comma", ","},
	{"ascii period", "."},
	{"ascii question mark", "?"},
	{"ascii exclamation mark", "!"},
	{"ascii semicolon", ";"},
	{"ascii colon", ":"},
	{"ascii double quote", "\""},
	{"ascii apostrophe", "'"},
	{"ascii left parenthesis", "("},
	{"ascii right parenthesis", ")"},
}

// punctuationAliases maps friendly names and literal marks to the text that is
// inserted into the sentence buffer.
var punctuationAliases = map[string]string{
	"dot":          "。",
	"period":       "。",
	"fullstop":     "。",
	"stop":         "。",
	"comma":        "，",
	"enum":         "、",
	"question":     "？",
	"questionmark": "？",
	"exclamation":  "！",
	"bang":         "！",
	"ellipsis":     "……",
	"dotdotdot":    "……",
	"dash":         "——",
	"quote":        "“",
	"paren":        "（",
	"bracket":      "【",
}

// punctuationByName merges the picker names, their literal marks and the short
// aliases into a single lookup table.
var punctuationByName = func() map[string]string {
	m := make(map[string]string)
	for _, p := range punctuationMarks {
		m[punctuationToken(p.name)] = p.text
		m[punctuationToken(p.text)] = p.text
	}
	for name, text := range punctuationAliases {
		m[punctuationToken(name)] = text
	}
	return m
}()

func punctuationToken(s string) string {
	return strings.ToLower(strings.TrimSpace(s))
}

// directPunctuationText reports whether line is a literal punctuation mark that
// should be appended straight to the buffer without a second pick.
func directPunctuationText(line string) (string, bool) {
	text, ok := punctuationByName[punctuationToken(line)]
	if !ok {
		return "", false
	}
	if punctuationToken(text) != punctuationToken(line) {
		return "", false
	}
	return text, true
}

// punctuationOptions resolves a punctuation name or literal mark to a single
// candidate, so it can travel through the normal pick flow (and topPick).
func punctuationOptions(line string) []pick {
	text, ok := punctuationByName[punctuationToken(line)]
	if !ok {
		return nil
	}
	return []pick{{text: text}}
}

// punctuationPickerOptions exposes the whole mark list as numbered candidates
// for the :p command.
func punctuationPickerOptions() []pick {
	opts := make([]pick, len(punctuationMarks))
	for i, p := range punctuationMarks {
		opts[i] = pick{text: p.text, order: i}
	}
	return opts
}
