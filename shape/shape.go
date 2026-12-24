// Package shape describes how a number, amount or date was written, never what it says.
package shape

import (
	"regexp"
	"strconv"
	"strings"
	"unicode"
	"unicode/utf8"

	"github.com/elaous/otel-utils/spec"
)

const (
	TooLong = "too_long"
	Empty   = "empty"
	Other   = "other"
)

const (
	currencySign = "¤"
	grouping     = `[.,'_ ⍽˽]`
	signed       = `[-−+]?`
	core         = `0(?:` + grouping + `000|` + grouping + `00` + grouping + `000)?(?:[.,]0{1,4})?`
	clock        = `hh?:mm(?::ss(?:\.f)?)?(?:[ ⍽˽]?a)?(?:Z|[+-]hh(?::?mm)?)?`
	ymd          = `yyyy[-/.](?:mm?[-/.]dd?|dd[-/.]mm)`
	dmy          = `(?:dd?|mm?|xx?)[-/.](?:dd?|mm?|xx?)[-/.](?:yyyy|yy)`
)

var (
	numberMask = regexp.MustCompile(`^(?:` + signed + core + `|\(` + core + `\))$`)
	moneyMask  = regexp.MustCompile(`^` + signed + `(?:¤[ ⍽˽]?)?(?:` + signed + core + `|\(` + core + `\))(?:[ ⍽˽]?¤)?$`)
	dateMask   = regexp.MustCompile(`^(?:(?:` + ymd + `|` + dmy + `)(?:(?:T| |, )` + clock + `)?|` + clock + `)$`)
	layoutMask = regexp.MustCompile(`^other:[0/\\.,;?]{1,40}$`)

	dateParts = regexp.MustCompile(`^(\d{1,4})([-/.])(\d{1,2})([-/.])(\d{1,4})(?:(T| |, )(.+))?$`)
	timeParts = regexp.MustCompile(`^(\d{1,2}):\d{2}(:\d{2}(\.\d+)?)?([ \x{00a0}\x{202f}]?[AaPp]\.?[Mm]\.?)?(Z|[+-]\d{2}(:?\d{2})?)?$`)
)

// ValidNumber reports whether s is something Number can return.
func ValidNumber(s string) bool {
	return fixed(s) || layoutMask.MatchString(s) || numberMask.MatchString(s)
}

// ValidMoney reports whether s is something Money can return.
func ValidMoney(s string) bool {
	return fixed(s) || layoutMask.MatchString(s) || moneyMask.MatchString(s)
}

// ValidDate reports whether s is something Date can return.
func ValidDate(s string) bool {
	return s == Other || s == TooLong || s == Empty || dateMask.MatchString(s)
}

func fixed(s string) bool { return s == TooLong || s == Empty }

func guard(s string) (string, bool) {
	switch {
	case s == "":
		return Empty, false
	case utf8.RuneCountInString(s) > spec.Values.MaxInput:
		return TooLong, false
	}
	return "", true
}

// Number is the mask of a typed number.
func Number(s string) string {
	if m, ok := guard(s); !ok {
		return m
	}
	if m, ok := number(s); ok {
		return m
	}
	return layout(s)
}

// Money is the mask of a typed amount, its currency shown as ¤.
func Money(s string) string {
	if m, ok := guard(s); !ok {
		return m
	}
	lead, rest := "", s
	if r, n := utf8.DecodeRuneInString(rest); r == '-' || r == '−' || r == '+' {
		lead, rest = string(r), rest[n:]
	}
	before, after := "", ""
	if sym := symbolAt(rest, strings.HasPrefix); sym != "" {
		rest = rest[len(sym):]
		sp, n := space(rest, utf8.DecodeRuneInString)
		before, rest = currencySign+sp, rest[n:]
	} else if sym := symbolAt(rest, strings.HasSuffix); sym != "" {
		rest = rest[:len(rest)-len(sym)]
		sp, n := space(rest, utf8.DecodeLastRuneInString)
		after, rest = sp+currencySign, rest[:len(rest)-n]
	}
	if before == "" {
		rest, lead = lead+rest, ""
	}
	if m, ok := number(rest); ok {
		return lead + before + m + after
	}
	return layout(s)
}

func symbolAt(s string, has func(string, string) bool) string {
	for _, c := range spec.Values.Currencies {
		if has(s, c) {
			return c
		}
	}
	for _, c := range spec.Values.Symbols {
		if has(s, c) {
			return c
		}
	}
	return ""
}

func space(s string, decode func(string) (rune, int)) (string, int) {
	r, n := decode(s)
	if m, ok := spaceMark(r); ok {
		return m, n
	}
	return "", 0
}

func spaceMark(r rune) (string, bool) {
	switch r {
	case ' ':
		return " ", true
	case '\u00a0':
		return "⍽", true
	case '\u202f', '\u2009':
		return "˽", true
	}
	return "", false
}

func separator(r rune) (string, bool) {
	switch r {
	case '.', ',', '_':
		return string(r), true
	case '\'', '’':
		return "'", true
	}
	return spaceMark(r)
}

func number(s string) (string, bool) {
	pre, post := "", ""
	if r, n := utf8.DecodeRuneInString(s); r == '-' || r == '−' || r == '+' {
		pre, s = string(r), s[n:]
	} else if len(s) > 2 && s[0] == '(' && s[len(s)-1] == ')' {
		pre, post, s = "(", ")", s[1:len(s)-1]
	}
	var runs []string
	var seps []string
	run := ""
	for _, r := range s {
		if r >= '0' && r <= '9' {
			run += string(r)
			continue
		}
		m, ok := separator(r)
		if !ok || run == "" {
			return "", false
		}
		runs, seps, run = append(runs, run), append(seps, m), ""
	}
	if run == "" {
		return "", false
	}
	runs = append(runs, run)
	body, ok := mask(runs, seps)
	return pre + body + post, ok
}

func mask(runs, seps []string) (string, bool) {
	n := len(seps)
	if n == 0 {
		return "0", true
	}
	last := seps[n-1]
	point := last == "." || last == ","
	if n == 1 {
		grouped := len(runs[1]) == 3 && len(runs[0]) <= 3 && runs[0][0] != '0'
		switch {
		case grouped:
			return "0" + last + "000", true
		case point:
			return "0" + last + zeros(runs[1]), true
		}
		return "", false
	}
	fraction := ""
	if point && seps[n-2] != last {
		fraction = last + zeros(runs[n])
		runs, seps = runs[:n], seps[:n-1]
	}
	g := seps[0]
	for _, s := range seps {
		if s != g {
			return "", false
		}
	}
	switch {
	case groups(runs, 3):
		return "0" + g + "000" + fraction, true
	case len(runs) > 2 && groups(runs, 2):
		return "0" + g + "00" + g + "000" + fraction, true
	}
	return "", false
}

// groups reports 3-digit grouping, or Indian grouping for size 2.
func groups(runs []string, size int) bool {
	if len(runs[0]) > size || len(runs[len(runs)-1]) != 3 {
		return false
	}
	for _, r := range runs[1 : len(runs)-1] {
		if len(r) != size {
			return false
		}
	}
	return true
}

func zeros(run string) string { return "0000"[:min(len(run), 4)] }

func layout(s string) string {
	var b strings.Builder
	b.WriteString("other:")
	other := false
	for _, r := range s {
		switch {
		case unicode.IsDigit(r):
			b.WriteByte('0')
			other = false
		case strings.ContainsRune(`/\.,;`, r):
			b.WriteRune(r)
			other = false
		case !other:
			b.WriteByte('?')
			other = true
		}
	}
	return b.String()
}

// Date is the pattern of a typed date or time; unclear day and month order shows as x.
func Date(s string) string {
	if m, ok := guard(s); !ok {
		return m
	}
	if m, ok := clockMask(s); ok {
		return m
	}
	p := dateParts.FindStringSubmatch(s)
	if p == nil {
		return Other
	}
	date, ok := datePattern(p[1], p[2], p[3], p[4], p[5])
	if !ok {
		return Other
	}
	if p[6] != "" {
		t, ok := clockMask(p[7])
		if !ok {
			return Other
		}
		date += p[6] + t
	}
	return date
}

func datePattern(a, s1, b, s2, c string) (string, bool) {
	x, y, z := atoi(a), atoi(b), atoi(c)
	switch {
	case len(a) == 4 && len(c) <= 2:
		switch {
		case within(y, 12) && within(z, 31):
			return "yyyy" + s1 + letters("m", b) + s2 + letters("d", c), true
		case within(z, 12) && within(y, 31) && len(b) == 2 && len(c) == 2:
			return "yyyy" + s1 + "dd" + s2 + "mm", true
		}
	case len(a) <= 2 && (len(c) == 4 || len(c) == 2) && z >= 0:
		first, second := "", ""
		switch {
		case within(x, 12) && within(y, 12):
			first, second = "x", "x"
		case within(x, 31) && within(y, 12):
			first, second = "d", "m"
		case within(x, 12) && within(y, 31):
			first, second = "m", "d"
		default:
			return "", false
		}
		return letters(first, a) + s1 + letters(second, b) + s2 + strings.Repeat("y", len(c)), true
	}
	return "", false
}

func clockMask(s string) (string, bool) {
	p := timeParts.FindStringSubmatch(s)
	if p == nil || atoi(p[1]) > 23 {
		return "", false
	}
	m := letters("h", p[1]) + ":mm"
	if p[2] != "" {
		m += ":ss"
	}
	if p[3] != "" {
		m += ".f"
	}
	if p[4] != "" {
		r, _ := utf8.DecodeRuneInString(p[4])
		sp, _ := spaceMark(r)
		m += sp
		m += "a"
	}
	switch zone := p[5]; {
	case zone == "Z":
		m += "Z"
	case len(zone) == 3:
		m += zone[:1] + "hh"
	case len(zone) == 5:
		m += zone[:1] + "hhmm"
	case len(zone) == 6:
		m += zone[:1] + "hh:mm"
	}
	return m, true
}

func letters(l, run string) string { return strings.Repeat(l, len(run)) }

func within(n, max int) bool { return n >= 1 && n <= max }

func atoi(s string) int {
	n, err := strconv.Atoi(s)
	if err != nil {
		return -1
	}
	return n
}
