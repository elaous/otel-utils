// Package report builds error reports that carry code locations and no user values.
package report

import (
	"crypto/rand"
	"encoding/hex"
	"fmt"
	"regexp"
	"runtime"
	"slices"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/elaous/otel-utils/shape"
	"github.com/elaous/otel-utils/spec"
)

const (
	unknown   = "<?>"
	maxSteps  = 50
	maxFrames = 30
)

var slot = regexp.MustCompile(`\{([a-zA-Z_][a-zA-Z0-9_]*):(number|money|date|locale|currency)\}`)

// Registry is an app's fixed messages by code, with typed {name:kind} slots.
type Registry map[string]string

// Render fills a message; every argument is reduced to its kind's shape.
func (r Registry) Render(code string, args map[string]string) string {
	msg, ok := r[code]
	if !ok {
		return unknown
	}
	return slot.ReplaceAllStringFunc(msg, func(m string) string {
		p := slot.FindStringSubmatch(m)
		v, ok := args[p[1]]
		if !ok {
			return unknown
		}
		switch p[2] {
		case "number":
			return shape.Number(v)
		case "money":
			return shape.Money(v)
		case "date":
			return shape.Date(v)
		case "locale":
			return shape.Locale(v)
		}
		if shape.ValidCurrency(v) {
			return v
		}
		return unknown
	})
}

var (
	quoted = regexp.MustCompile("^(?:\"[^\"\n]*\"|`[^`\n]*`)")
	single = regexp.MustCompile(`^'[^'\n]*'`)
	url    = regexp.MustCompile("^[A-Za-z][A-Za-z0-9+.-]*://[^\\s\"'`]+")
	email  = regexp.MustCompile("^[^\\s\"'`<>()\\[\\]:,;=]+@[^\\s\"'`<>()\\[\\]:,;=]+")
	path   = regexp.MustCompile("^[^\\s\"'`<>()\\[\\]{},;:=]*[/\\\\][^\\s\"'`<>()\\[\\]{},;:=]*")
	word   = regexp.MustCompile("^[^\\s.,:;()\\[\\]{}=\\-'\"`!?<>/\\\\@|+*#%&$^~]+")
	digits = regexp.MustCompile(`^[0-9]+$`)
	runs   = regexp.MustCompile(`<\?>(?: <\?>)+`)
)

const punctuation = ".,:;()[]{}=-'\"`!?<>/"

// Scrub keeps the listed words of a third-party error text and masks the rest.
// words are the app's own safe terms.
func Scrub(text string, words ...string) string {
	cut := false
	if r := []rune(text); len(r) > spec.Values.MaxText {
		text, cut = string(r[:spec.Values.MaxText]), true
	}
	var out strings.Builder
	before, last, prev := "", "", rune(0)
	own := make([]string, len(words))
	for i, w := range words {
		own[i] = lower(w)
	}
	for i := 0; i < len(text); {
		rest := text[i:]
		token, repl := "", ""
		if m := quoted.FindString(rest); m != "" {
			token, repl = m, "<value>"
		} else if m := single.FindString(rest); m != "" && !wordRune(prev) {
			token, repl = m, "<value>"
		} else if m := url.FindString(rest); m != "" {
			token, repl = m, "<url>"
		} else if m := email.FindString(rest); m != "" {
			token, repl = m, "<email>"
		} else if m := path.FindString(rest); m != "" && len(m) > 1 {
			token, repl = m, "<path>"
		} else if m := word.FindString(rest); m != "" {
			token, repl = m, scrubWord(m, before, last, own)
			before, last = last, lower(m)
		} else {
			r := []rune(rest)[0]
			token = string(r)
			switch {
			case strings.ContainsRune(punctuation, r):
				repl = token
			case strings.ContainsRune(" \t\r\n", r):
				repl = " "
			default:
				repl = unknown
			}
		}
		if repl != " " && repl != ":" && repl != "=" && word.FindString(token) != token {
			before, last = "", ""
		}
		out.WriteString(repl)
		prev = []rune(token)[len([]rune(token))-1]
		i += len(token)
	}
	s := runs.ReplaceAllString(out.String(), unknown)
	if cut {
		s += "…"
	}
	return s
}

func wordRune(r rune) bool { return r != 0 && word.MatchString(string(r)) }

func scrubWord(w, before, previous string, extra []string) string {
	l := lower(w)
	switch {
	case digits.MatchString(w):
		keep := spec.Values.KeepAfter
		if len(w) <= 3 && (slices.Contains(keep, previous) || slices.Contains(keep, before+" "+previous)) {
			return w
		}
		return strings.Repeat("0", len(w))
	case slices.Contains(spec.Values.Vocabulary, l), slices.Contains(extra, l):
		return w
	}
	return unknown
}

// lower folds ASCII only, so no other letter turns into a listed word.
func lower(s string) string {
	return strings.Map(func(r rune) rune {
		if r >= 'A' && r <= 'Z' {
			return r + 'a' - 'A'
		}
		return r
	}, s)
}

// Frame is a place in the code.
type Frame struct {
	Func string `json:"func"`
	File string `json:"file"`
	Line int    `json:"line"`
}

// Stack is the caller's chain of code locations, without argument values.
func Stack(skip int) []Frame {
	pc := make([]uintptr, maxFrames)
	n := runtime.Callers(skip+2, pc)
	frames := runtime.CallersFrames(pc[:n])
	var out []Frame
	for {
		f, more := frames.Next()
		if f.Function != "" && !strings.HasPrefix(f.Function, "runtime.") {
			out = append(out, Frame{Func: f.Function, File: tail(f.File), Line: f.Line})
		}
		if !more {
			return out
		}
	}
}

var home = func() *regexp.Regexp {
	return regexp.MustCompile(`^(?:.*/)?(?:` + strings.Join(spec.Values.HomeDirs, "|") + `)/[^/]+/`)
}()

// tail drops the home folder, then keeps the last three path parts.
func tail(file string) string {
	p := strings.Split(home.ReplaceAllString(strings.ReplaceAll(file, `\`, "/"), ""), "/")
	return strings.Join(p[max(0, len(p)-3):], "/")
}

// Step is one thing that happened before an error.
type Step struct {
	Code    string `json:"code"`
	Message string `json:"message"`
	MS      int64  `json:"ms"`
}

// Trail collects the steps of one request, enough to replay it.
type Trail struct {
	ID    string `json:"id"`
	Steps []Step `json:"steps"`
	reg   Registry
	start time.Time
	mu    sync.Mutex
}

// NewTrail has a random id that belongs to no person.
func NewTrail(reg Registry) *Trail {
	b := make([]byte, 16)
	_, _ = rand.Read(b)
	return &Trail{ID: hex.EncodeToString(b), reg: reg, start: time.Now()}
}

// Add records a step by its listed code, keeping the latest steps.
func (t *Trail) Add(code string, args map[string]string) {
	if _, ok := t.reg[code]; !ok {
		code = unknown
	}
	t.mu.Lock()
	defer t.mu.Unlock()
	t.Steps = append(t.Steps, Step{code, t.reg.Render(code, args), time.Since(t.start).Milliseconds()})
	if len(t.Steps) > maxSteps {
		t.Steps = t.Steps[1:]
	}
}

// Error is one report.
type Error struct {
	Code    string
	Message string
	Type    string
	Cause   string
	Stack   []Frame
	Trail   *Trail
}

// New builds a report for cause, located at the caller. words extends Scrub.
func (r Registry) New(code string, args map[string]string, cause error, trail *Trail, words ...string) Error {
	e := Error{Code: code, Message: r.Render(code, args), Stack: Stack(1), Trail: trail}
	if _, ok := r[code]; !ok {
		e.Code = unknown
	}
	if cause != nil {
		e.Type, e.Cause = fmt.Sprintf("%T", cause), Scrub(text(cause), words...)
	}
	return e
}

// text reads an error that may panic, such as a typed nil.
func text(err error) (s string) {
	defer func() {
		if recover() != nil {
			s = unknown
		}
	}()
	return err.Error()
}

// Error is the line for a log.
func (e Error) Error() string {
	s := e.Code + " " + e.Message
	if e.Cause != "" {
		s += ": " + e.Cause
	}
	if len(e.Stack) > 0 {
		s += " (" + e.Stack[0].File + ":" + strconv.Itoa(e.Stack[0].Line) + ")"
	}
	return s
}

// Attributes are the only OpenTelemetry attributes to set for the report.
func (e Error) Attributes() map[string]string {
	a := map[string]string{"error.code": e.Code, "error.message": e.Message}
	if e.Type != "" {
		a["exception.type"], a["exception.message"] = e.Type, e.Cause
	}
	var b strings.Builder
	for _, f := range e.Stack {
		fmt.Fprintf(&b, "at %s (%s:%d)\n", f.Func, f.File, f.Line)
	}
	a["exception.stacktrace"] = strings.TrimSuffix(b.String(), "\n")
	if e.Trail != nil {
		e.Trail.mu.Lock()
		defer e.Trail.mu.Unlock()
		steps := make([]string, len(e.Trail.Steps))
		for i, s := range e.Trail.Steps {
			steps[i] = fmt.Sprintf("+%dms %s %s", s.MS, s.Code, s.Message)
		}
		a["app.trail.id"], a["app.trail.steps"] = e.Trail.ID, strings.Join(steps, "\n")
	}
	return a
}
