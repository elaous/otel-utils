"""How a number, amount or date was written, never what it says."""

import re
import unicodedata

from .values import VALUES

_GROUPING = "[.,'_ ⍽˽]"
_SIGNED = "[-−+]?"
_CORE = rf"0(?:{_GROUPING}000|{_GROUPING}00{_GROUPING}000)?(?:[.,]0{{1,4}})?"
_CLOCK = r"hh?:mm(?::ss(?:\.f)?)?(?:[ ⍽˽]?a)?(?:Z|[+-]hh(?::?mm)?)?"
_YMD = r"yyyy[-/.](?:mm?[-/.]dd?|dd[-/.]mm)"
_DMY = r"(?:dd?|mm?|xx?)[-/.](?:dd?|mm?|xx?)[-/.](?:yyyy|yy)"

_NUMBER_MASK = re.compile(rf"(?:{_SIGNED}{_CORE}|\({_CORE}\))")
_MONEY_MASK = re.compile(rf"{_SIGNED}(?:¤[ ⍽˽]?)?(?:{_SIGNED}{_CORE}|\({_CORE}\))(?:[ ⍽˽]?¤)?")
_DATE_MASK = re.compile(rf"(?:(?:{_YMD}|{_DMY})(?:(?:T| |, ){_CLOCK})?|{_CLOCK})")
_LAYOUT_MASK = re.compile(r"other:[0/\\.,;?]{1,40}")
_DATE_PARTS = re.compile(r"([0-9]{1,4})([-/.])([0-9]{1,2})([-/.])([0-9]{1,4})(?:(T| |, )(.+))?")
_TIME_PARTS = re.compile(
    r"([0-9]{1,2}):[0-9]{2}(:[0-9]{2}(\.[0-9]+)?)?([ \u00a0\u202f]?[AaPp]\.?[Mm]\.?)?(Z|[+-][0-9]{2}(:?[0-9]{2})?)?"
)

_SPACES = {" ": " ", "\u00a0": "⍽", "\u202f": "˽", "\u2009": "˽"}
_SEPARATORS = {".": ".", ",": ",", "_": "_", "'": "'", "’": "'", **_SPACES}
_SCRIPTS = {
    "LATIN": "latin", "CYRILLIC": "cyrillic", "GREEK": "greek", "ARABIC": "arabic", "HEBREW": "hebrew",
    "DEVANAGARI": "devanagari", "CJK": "han", "HIRAGANA": "kana", "KATAKANA": "kana", "HANGUL": "hangul",
    "THAI": "thai", "IDEOGRAPHIC": "han", "FEMININE": "latin", "MASCULINE": "latin",
}


def _fixed(s):
    return s in ("too_long", "empty")


def valid_number(s):
    return _fixed(s) or bool(_LAYOUT_MASK.fullmatch(s) or _NUMBER_MASK.fullmatch(s))


def valid_money(s):
    return _fixed(s) or bool(_LAYOUT_MASK.fullmatch(s) or _MONEY_MASK.fullmatch(s))


def valid_date(s):
    return s == "other" or _fixed(s) or bool(_DATE_MASK.fullmatch(s))


def valid_currency(code):
    return code in VALUES["currencies"]


def _guard(s):
    if not s:
        return "empty"
    return "too_long" if len(s) > VALUES["maxInput"] else None


def number(s):
    return _guard(s) or _number_core(s) or _layout(s)


def money(s):
    bad = _guard(s)
    if bad:
        return bad
    lead, rest = "", s
    if rest[0] in "-−+":
        lead, rest = rest[0], rest[1:]
    before = after = ""
    symbols = VALUES["currencies"] + VALUES["symbols"]
    head = next((c for c in symbols if rest.startswith(c)), None)
    end = None if head else next((c for c in symbols if rest.endswith(c)), None)
    if head:
        rest = rest[len(head):]
        space = _SPACES.get(rest[:1], "")
        before = "¤" + space
        rest = rest[len(space):]
    elif end:
        rest = rest[: -len(end)]
        space = _SPACES.get(rest[-1:], "")
        after = space + "¤"
        rest = rest[: len(rest) - len(space)]
    if not before:
        rest, lead = lead + rest, ""
    m = _number_core(rest)
    return _layout(s) if m is None else lead + before + m + after


def _number_core(s):
    pre = post = ""
    if s[:1] and s[0] in "-−+":
        pre, s = s[0], s[1:]
    elif len(s) > 2 and s[0] == "(" and s[-1] == ")":
        pre, post, s = "(", ")", s[1:-1]
    runs, seps, run = [], [], ""
    for r in s:
        if "0" <= r <= "9":
            run += r
            continue
        mark = _SEPARATORS.get(r)
        if not mark or not run:
            return None
        runs.append(run)
        seps.append(mark)
        run = ""
    if not run:
        return None
    runs.append(run)
    body = _mask(runs, seps)
    return None if body is None else pre + body + post


def _zeros(run):
    return "0000"[: min(len(run), 4)]


def _mask(runs, seps):
    n = len(seps)
    if n == 0:
        return "0"
    last = seps[-1]
    point = last in (".", ",")
    if n == 1:
        if len(runs[1]) == 3 and len(runs[0]) <= 3 and runs[0][0] != "0":
            return f"0{last}000"
        return f"0{last}{_zeros(runs[1])}" if point else None
    fraction = ""
    if point and seps[-2] != last:
        fraction = last + _zeros(runs[n])
        runs, seps = runs[:n], seps[:-1]
    g = seps[0]
    if any(s != g for s in seps):
        return None
    if _groups(runs, 3):
        return f"0{g}000{fraction}"
    if len(runs) > 2 and _groups(runs, 2):
        return f"0{g}00{g}000{fraction}"
    return None


def _groups(runs, size):
    if len(runs[0]) > size or len(runs[-1]) != 3:
        return False
    return all(len(r) == size for r in runs[1:-1])


def _layout(s):
    out, other = "other:", False
    for r in s:
        if r.isdecimal():
            out += "0"
        elif r in "/\\.,;":
            out += r
        else:
            if not other:
                out += "?"
            other = True
            continue
        other = False
    return out


def date(s):
    bad = _guard(s)
    if bad:
        return bad
    time_only = _clock(s)
    if time_only:
        return time_only
    p = _DATE_PARTS.fullmatch(s)
    if not p:
        return "other"
    day = _date_pattern(p[1], p[2], p[3], p[4], p[5])
    if not day:
        return "other"
    if not p[6]:
        return day
    at = _clock(p[7])
    return day + p[6] + at if at else "other"


def _within(n, top):
    return 1 <= n <= top


def _date_pattern(a, s1, b, s2, c):
    x, y, z = int(a), int(b), int(c)
    if len(a) == 4 and len(c) <= 2:
        if _within(y, 12) and _within(z, 31):
            return f"yyyy{s1}{'m' * len(b)}{s2}{'d' * len(c)}"
        if _within(z, 12) and _within(y, 31) and len(b) == 2 and len(c) == 2:
            return f"yyyy{s1}dd{s2}mm"
        return None
    if len(a) > 2 or len(c) not in (2, 4):
        return None
    if _within(x, 12) and _within(y, 12):
        first, second = "x", "x"
    elif _within(x, 31) and _within(y, 12):
        first, second = "d", "m"
    elif _within(x, 12) and _within(y, 31):
        first, second = "m", "d"
    else:
        return None
    return first * len(a) + s1 + second * len(b) + s2 + "y" * len(c)


def _clock(s):
    p = _TIME_PARTS.fullmatch(s)
    if not p or int(p[1]) > 23:
        return None
    m = "h" * len(p[1]) + ":mm"
    if p[2]:
        m += ":ss"
    if p[3]:
        m += ".f"
    if p[4]:
        m += _SPACES.get(p[4][0], "") + "a"
    zone = p[5]
    if zone == "Z":
        m += "Z"
    elif zone:
        m += zone[0] + {3: "hh", 5: "hhmm", 6: "hh:mm"}[len(zone)]
    return m


def lower(text):
    """Fold ASCII only, so no other letter turns into a listed word."""
    return re.sub("[A-Z]+", lambda m: m[0].lower(), text)


def language(tag):
    first = lower(tag).replace("_", "-").split("-")[0]
    return first if first in VALUES["languages"] else "other"


def locale(tag):
    lang = language(tag)
    if lang == "other":
        return lang
    for part in tag.replace("_", "-").split("-")[1:]:
        if len(part) == 1:
            break
        if part.upper() in VALUES["regions"]:
            return f"{lang}-{part.upper()}"
    return lang


def script(text):
    count, best = {}, "none"
    for r in text:
        if not unicodedata.category(r).startswith("L"):
            continue
        first = unicodedata.name(r, "").removeprefix("FULLWIDTH ").removeprefix("HALFWIDTH ").split(" ")[0]
        name = _SCRIPTS.get(first, "other")
        count[name] = count.get(name, 0) + 1
        if count[name] > count.get(best, 0):
            best = name
    return best
