package shape

import (
	"slices"
	"strings"
	"unicode"

	"github.com/elaous/otel-utils/spec"
)

var scripts = []struct {
	name  string
	table *unicode.RangeTable
}{
	{"latin", unicode.Latin}, {"cyrillic", unicode.Cyrillic}, {"greek", unicode.Greek}, {"arabic", unicode.Arabic},
	{"hebrew", unicode.Hebrew}, {"devanagari", unicode.Devanagari}, {"han", unicode.Han}, {"kana", unicode.Hiragana},
	{"kana", unicode.Katakana}, {"hangul", unicode.Hangul}, {"thai", unicode.Thai},
}

// ValidCurrency reports an ISO 4217 code.
func ValidCurrency(c string) bool { return slices.Contains(spec.Values.Currencies, c) }

// Language is the listed language of a tag, or Other.
func Language(tag string) string {
	l, _, _ := strings.Cut(strings.ReplaceAll(lower(tag), "_", "-"), "-")
	if slices.Contains(spec.Values.Languages, l) {
		return l
	}
	return Other
}

// Locale is a listed language with its listed region, or Other.
func Locale(tag string) string {
	l := Language(tag)
	if l == Other {
		return Other
	}
	parts := strings.Split(strings.ReplaceAll(tag, "_", "-"), "-")
	for _, p := range parts[1:] {
		if len(p) == 1 {
			break
		}
		if r := strings.ToUpper(p); slices.Contains(spec.Values.Regions, r) {
			return l + "-" + r
		}
	}
	return l
}

// Script is the writing system of most letters, "other" or "none".
func Script(text string) string {
	count := map[string]int{}
	best := "none"
	for _, r := range text {
		if !unicode.IsLetter(r) {
			continue
		}
		name := Other
		for _, s := range scripts {
			if unicode.Is(s.table, r) {
				name = s.name
				break
			}
		}
		count[name]++
		if count[name] > count[best] {
			best = name
		}
	}
	return best
}

// ValidScript reports something Script can return.
func ValidScript(s string) bool {
	if s == Other || s == "none" {
		return true
	}
	return slices.ContainsFunc(scripts, func(x struct {
		name  string
		table *unicode.RangeTable
	}) bool {
		return x.name == s
	})
}

func lower(s string) string {
	return strings.Map(func(r rune) rune {
		if r >= 'A' && r <= 'Z' {
			return r + 'a' - 'A'
		}
		return r
	}, s)
}
