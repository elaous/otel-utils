package report

import (
	"encoding/json"
	"errors"
	"os"
	"strings"
	"sync"
	"testing"
)

type cases struct {
	Scrub    [][2]string
	Messages Registry
	Files    [][2]string
	Render   []json.RawMessage
}

func load(t testing.TB) (c cases) {
	b, err := os.ReadFile("../spec/errors.json")
	if err != nil {
		t.Fatal(err)
	}
	if err := json.Unmarshal(b, &c); err != nil {
		t.Fatal(err)
	}
	return c
}

func TestScrubAndRenderVectors(t *testing.T) {
	c := load(t)
	for _, v := range c.Scrub {
		if got := Scrub(v[0]); got != v[1] {
			t.Errorf("Scrub(%q) = %q, want %q", v[0], got, v[1])
		}
	}
	for _, raw := range c.Render {
		var code, want string
		var args map[string]string
		if err := json.Unmarshal(raw, &[]any{&code, &args, &want}); err != nil {
			t.Fatal(err)
		}
		if got := c.Messages.Render(code, args); got != want {
			t.Errorf("Render(%s, %v) = %q, want %q", code, args, got, want)
		}
	}
}

func FuzzScrubKeepsNoUnlistedWord(f *testing.F) {
	for _, v := range load(f).Scrub {
		f.Add(v[0])
	}
	f.Fuzz(func(t *testing.T, s string) {
		got := Scrub("zzqx " + s + " zzqx")
		if strings.Contains(got, "zzqx") {
			t.Errorf("Scrub(%q) = %q keeps an unlisted word", s, got)
		}
	})
}

func TestScrubCutsLongText(t *testing.T) {
	if got := Scrub(strings.Repeat("error ", 200)); !strings.HasSuffix(got, "…") || len(got) > 520 {
		t.Errorf("not cut: %d", len(got))
	}
	if got := Scrub("isbn missing", "isbn"); got != "isbn missing" {
		t.Errorf("own words = %q", got)
	}
}

func TestReportHasPlaceAndTrailButNoValues(t *testing.T) {
	reg := Registry{"ORD-001": "quantity {qty:number} rejected", "STEP-1": "form sent in {loc:locale}"}
	trail := NewTrail(reg)
	trail.Add("STEP-1", map[string]string{"loc": "pt-BR"})
	trail.Add("maria", nil)
	e := reg.New("ORD-001", map[string]string{"qty": "987654"}, errors.New("no row for maria"), trail)
	a := e.Attributes()
	all := e.Error()
	for _, v := range a {
		all += v
	}
	if strings.Contains(all, "maria") || strings.Contains(all, "987654") {
		t.Errorf("a value leaked: %s", all)
	}
	if !strings.Contains(a["exception.stacktrace"], "report/report_test.go:") || a["exception.message"] != "no row for <?>" {
		t.Errorf("attributes = %v", a)
	}
	if !strings.Contains(a["app.trail.steps"], "STEP-1 form sent in pt-BR") || len(a["app.trail.id"]) != 32 {
		t.Errorf("trail = %v", a)
	}
	for range maxSteps + 5 {
		trail.Add("STEP-1", nil)
	}
	if len(trail.Steps) != maxSteps {
		t.Errorf("%d steps", len(trail.Steps))
	}
}

type broken struct{}

func (b *broken) Error() string { return []string{}[0] }

func TestHomeFoldersAndHostileCauses(t *testing.T) {
	for _, v := range load(t).Files {
		if got := tail(v[0]); got != v[1] {
			t.Errorf("tail(%q) = %q, want %q", v[0], got, v[1])
		}
	}
	trail := NewTrail(Registry{"A": "a"})
	var wg sync.WaitGroup
	for range 4 {
		wg.Add(1)
		go func() {
			defer wg.Done()
			trail.Add("A", nil)
			Registry{}.New("A", nil, (*broken)(nil), trail).Attributes()
		}()
	}
	wg.Wait()
}
