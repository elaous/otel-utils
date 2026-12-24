"""Error reports that carry code locations and no user values."""

import re
import secrets
import time
import traceback

from . import shape
from .values import VALUES

UNKNOWN = "<?>"
MAX_STEPS = 50
MAX_FRAMES = 30
PUNCTUATION = ".,:;()[]{}=-'\"`!?<>/"

_SLOT = re.compile(r"\{([a-zA-Z_]+):(number|money|date|locale|currency)\}")
_FILL = {
    "number": shape.number,
    "money": shape.money,
    "date": shape.date,
    "locale": shape.locale,
    "currency": lambda v: v if shape.valid_currency(v) else UNKNOWN,
}
_PATTERNS = [
    (re.compile(r'"[^"\n]*"|`[^`\n]*`'), "<value>"),
    (re.compile(r"'[^'\n]*'"), "<value>"),
    (re.compile(r"[A-Za-z][A-Za-z0-9+.-]*://[^ \t\n\f\r\"'`]+"), "<url>"),
    (re.compile(r"[^ \t\n\f\r\"'`<>()\[\]:,;=]+@[^ \t\n\f\r\"'`<>()\[\]:,;=]+"), "<email>"),
    (re.compile(r"[^ \t\n\f\r\"'`<>()\[\]{},;:=]*[/\\][^ \t\n\f\r\"'`<>()\[\]{},;:=]*"), "<path>"),
]
_WORD = re.compile(r"[^ \t\n\f\r.,:;()\[\]{}=\-'\"`!?<>/\\@|+*#%&$^~]+")


def render(registry, code, args=None):
    """Fill a registry message; every argument is reduced to its kind's shape."""
    if code not in registry:
        return UNKNOWN
    args = args or {}
    return _SLOT.sub(lambda m: _FILL[m[2]](str(args[m[1]])) if m[1] in args else UNKNOWN, registry[code])


def scrub(text, words=()):
    """Keep the listed words of a third-party error text and mask the rest."""
    cut = len(text) > VALUES["maxText"]
    text = text[: VALUES["maxText"]]
    out, last, prev, i = [], "", "", 0
    while i < len(text):
        token = repl = None
        for pattern, mark in _PATTERNS:
            m = pattern.match(text, i)
            if not m:
                continue
            if m[0].startswith("'") and prev and _WORD.match(prev):
                continue
            if mark == "<path>" and len(m[0]) < 2:
                continue
            token, repl = m[0], mark
            break
        if token is None:
            m = _WORD.match(text, i)
            if m:
                token = m[0]
                repl = _scrub_word(token, last, words)
                last = token.lower()
            else:
                token = text[i]
                if token in PUNCTUATION:
                    repl = token
                else:
                    repl = " " if token in " \t\r\n" else UNKNOWN
        out.append(repl)
        prev = token[-1]
        i += len(token)
    s = re.sub(r"<\?>(?: <\?>)+", UNKNOWN, "".join(out))
    return s + "…" if cut else s


def _scrub_word(word, previous, extra):
    low = word.lower()
    if re.fullmatch(r"[0-9]+", word):
        return word if len(word) <= 5 and previous in VALUES["keepAfter"] else "0" * len(word)
    return word if low in VALUES["vocabulary"] or low in extra else UNKNOWN


def frames(exc=None):
    """Code locations of an exception or of the caller, without source or locals."""
    stack = traceback.extract_tb(exc.__traceback__) if exc else traceback.extract_stack()[:-2]
    return [
        {"func": f.name, "file": "/".join(f.filename.replace("\\", "/").split("/")[-3:]), "line": f.lineno}
        for f in stack[-MAX_FRAMES:]
    ][::-1]


class Trail:
    """Steps of one request, enough to replay it; the id belongs to no person."""

    def __init__(self, registry):
        self.registry = registry
        self.id = secrets.token_hex(16)
        self.steps = []
        self._start = time.monotonic()

    def add(self, code, args=None):
        known = code if code in self.registry else UNKNOWN
        ms = int((time.monotonic() - self._start) * 1000)
        self.steps.append({"code": known, "message": render(self.registry, known, args), "ms": ms})
        del self.steps[:-MAX_STEPS]


def attributes(registry, code, args=None, cause=None, trail=None, words=()):
    """The only OpenTelemetry attributes to set for a failure."""
    a = {
        "error.code": code if code in registry else UNKNOWN,
        "error.message": render(registry, code, args),
    }
    where = frames(cause if cause and cause.__traceback__ else None)
    a["exception.stacktrace"] = "\n".join(f"at {f['func']} ({f['file']}:{f['line']})" for f in where)
    if cause:
        a["exception.type"] = type(cause).__name__
        a["exception.message"] = scrub(str(cause), words)
    if trail:
        a["app.trail.id"] = trail.id
        a["app.trail.steps"] = "\n".join(f"+{s['ms']}ms {s['code']} {s['message']}" for s in trail.steps)
    return a
