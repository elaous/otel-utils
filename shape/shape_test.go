package shape

import (
	"encoding/json"
	"os"
	"strings"
	"testing"
	"unicode"
)

var kinds = map[string]struct {
	of    func(string) string
	valid func(string) bool
}{
	"number": {Number, ValidNumber},
	"money":  {Money, ValidMoney},
	"date":   {Date, ValidDate},
}

func TestVectors(t *testing.T) {
	b, err := os.ReadFile("../spec/shapes.json")
	if err != nil {
		t.Fatal(err)
	}
	var vectors map[string][][2]string
	if err := json.Unmarshal(b, &vectors); err != nil {
		t.Fatal(err)
	}
	for kind, list := range vectors {
		for _, v := range list {
			got := kinds[kind].of(v[0])
			if got != v[1] {
				t.Errorf("%s(%q) = %q, want %q", kind, v[0], got, v[1])
			}
			if !kinds[kind].valid(got) {
				t.Errorf("%s(%q) = %q does not validate", kind, v[0], got)
			}
		}
	}
}

func FuzzNothingTypedComesOut(f *testing.F) {
	for _, s := range []string{"R$ 1.234,56", "03/04/2026 9:05 PM", "João 123", "-(5)", "1_000 USD"} {
		f.Add(s)
	}
	f.Fuzz(func(t *testing.T, s string) {
		for kind, k := range kinds {
			got := k.of(s)
			if !k.valid(got) {
				t.Errorf("%s(%q) = %q does not validate", kind, s, got)
			}
			for _, r := range strings.TrimPrefix(got, "other:") {
				if unicode.IsDigit(r) && r != '0' {
					t.Errorf("%s(%q) = %q holds a digit", kind, s, got)
				}
			}
		}
	})
}

func TestCodes(t *testing.T) {
	for in, want := range map[string]string{"pt-BR": "pt-BR", "PT_br": "pt-BR", "zh-Hant-TW": "zh-TW", "en": "en", "xx-US": Other, "en-ZZ": "en", "": Other} {
		if got := Locale(in); got != want {
			t.Errorf("Locale(%q) = %q, want %q", in, got, want)
		}
	}
	for in, want := range map[string]string{"olá": "latin", "привет": "cyrillic", "123": "none", "かな": "kana"} {
		if got := Script(in); got != want || !ValidScript(got) {
			t.Errorf("Script(%q) = %q, want %q", in, got, want)
		}
	}
	if !ValidCurrency("BRL") || ValidCurrency("R$") || ValidScript("João") {
		t.Error("a code list accepts the wrong thing")
	}
}
