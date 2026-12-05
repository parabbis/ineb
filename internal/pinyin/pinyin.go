package pinyin

import (
	"sort"
	"strings"
)

var toneMarks = map[rune]rune{
	'ā': 'a', 'á': 'a', 'ǎ': 'a', 'à': 'a',
	'ē': 'e', 'é': 'e', 'ě': 'e', 'è': 'e',
	'ī': 'i', 'í': 'i', 'ǐ': 'i', 'ì': 'i',
	'ō': 'o', 'ó': 'o', 'ǒ': 'o', 'ò': 'o',
	'ū': 'u', 'ú': 'u', 'ǔ': 'u', 'ù': 'u',
	'ǖ': 'v', 'ǘ': 'v', 'ǚ': 'v', 'ǜ': 'v',
	'ü': 'v', 'ê': 'e', 'ḿ': 'm', 'ń': 'n', 'ň': 'n',
}

type Pick struct {
	Text  string
	Freq  int
	Order int
}

func Normalize(s string) string {
	s = strings.ToLower(strings.TrimSpace(s))
	s = strings.ReplaceAll(s, "u:", "v")
	var b strings.Builder
	for _, r := range s {
		if r >= '1' && r <= '5' {
			continue
		}
		if mapped, ok := toneMarks[r]; ok {
			r = mapped
		}
		b.WriteRune(r)
	}
	return b.String()
}

func splitSyllables(s string) []string {
	memo := map[string][]string{"": {}}
	var split func(string) []string
	split = func(rest string) []string {
		if got, ok := memo[rest]; ok {
			return got
		}
		var best []string
		for i := 1; i <= len(rest); i++ {
			head := rest[:i]
			if _, ok := candidates[head]; !ok {
				continue
			}
			tail := split(rest[i:])
			if tail == nil {
				continue
			}
			parts := append([]string{head}, tail...)
			if best == nil || len(parts) < len(best) {
				best = parts
			}
		}
		memo[rest] = best
		return best
	}
	return split(s)
}

func SyllablesFor(line string) []string {
	fields := strings.Fields(line)
	if len(fields) > 1 {
		syls := make([]string, 0, len(fields))
		for _, f := range fields {
			syls = append(syls, Normalize(f))
		}
		return syls
	}
	s := Normalize(line)
	if _, ok := candidates[s]; ok {
		return []string{s}
	}
	return splitSyllables(s)
}

func Options(syls []string) []Pick {
	if len(syls) == 0 || len(syls) > 5 {
		return nil
	}
	lists := make([][]rune, len(syls))
	for i, syl := range syls {
		chars := candidates[syl]
		if chars == "" {
			return nil
		}
		lists[i] = []rune(chars)
	}

	if len(syls) == 1 {
		opts := make([]Pick, 0, len(lists[0]))
		for i, ch := range lists[0] {
			opts = append(opts, Pick{Text: string(ch), Order: i})
		}
		return opts
	}

	var opts []Pick
	var walk func(int, string, int)
	walk = func(i int, prefix string, order int) {
		if i == len(lists) {
			opts = append(opts, Pick{Text: prefix, Freq: wordFreq[prefix], Order: order})
			return
		}
		for j, ch := range lists[i] {
			walk(i+1, prefix+string(ch), order*10+j)
		}
	}
	walk(0, "", 0)
	sort.SliceStable(opts, func(i, j int) bool {
		if opts[i].Freq != opts[j].Freq {
			return opts[i].Freq > opts[j].Freq
		}
		return opts[i].Order < opts[j].Order
	})
	if len(opts) > 5 {
		opts = opts[:5]
	}
	return opts
}

func TopPick(line string) (string, bool) {
	opts := Options(SyllablesFor(line))
	if len(opts) == 0 {
		return "", false
	}
	return opts[0].Text, true
}
