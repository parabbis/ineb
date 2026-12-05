package punctuation

import "strings"

type Mark struct {
	Name string
	Text string
}

var marks = []Mark{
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

var aliases = map[string]string{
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

var byName = func() map[string]string {
	m := make(map[string]string)
	for _, mark := range marks {
		m[token(mark.Name)] = mark.Text
		m[token(mark.Text)] = mark.Text
	}
	for name, text := range aliases {
		m[token(name)] = text
	}
	return m
}()

func token(s string) string {
	return strings.ToLower(strings.TrimSpace(s))
}

func DirectText(line string) (string, bool) {
	text, ok := byName[token(line)]
	if !ok {
		return "", false
	}
	if token(text) != token(line) {
		return "", false
	}
	return text, true
}

func Resolve(line string) (string, bool) {
	text, ok := byName[token(line)]
	if !ok {
		return "", false
	}
	return text, true
}

func PickerTexts() []string {
	texts := make([]string, len(marks))
	for i, mark := range marks {
		texts[i] = mark.Text
	}
	return texts
}
