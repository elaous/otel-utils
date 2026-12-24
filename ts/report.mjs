import values from "../spec/values.json" with { type: "json" };
import { date, locale, money, number, validCurrency } from "./shape.mjs";

const UNKNOWN = "<?>";
const MAX_STEPS = 50;
const MAX_FRAMES = 30;
const PUNCTUATION = ".,:;()[]{}=-'\"`!?<>/";
const slot = /\{([a-zA-Z_]+):(number|money|date|locale|currency)\}/g;
const fill = { number, money, date, locale, currency: (v) => (validCurrency(v) ? v : UNKNOWN) };

const patterns = [
  [/"[^"\n]*"|`[^`\n]*`/y, "<value>"],
  [/'[^'\n]*'/y, "<value>"],
  [/[A-Za-z][A-Za-z0-9+.-]*:\/\/[^ \t\n\f\r"'`]+/y, "<url>"],
  [/[^ \t\n\f\r"'`<>()[\]:,;=]+@[^ \t\n\f\r"'`<>()[\]:,;=]+/y, "<email>"],
  [/[^ \t\n\f\r"'`<>()[\]{},;:=]*[/\\][^ \t\n\f\r"'`<>()[\]{},;:=]*/y, "<path>"],
];
const word = /[^ \t\n\f\r.,:;()[\]{}=\-'"`!?<>/\\@|+*#%&$^~]+/y;

const at = (re, s, i) => {
  re.lastIndex = i;
  return re.exec(s)?.[0];
};

/** Renders a registry message; every argument is reduced to its kind's shape. */
export function render(registry, code, args = {}) {
  if (!Object.hasOwn(registry, code)) return UNKNOWN;
  return registry[code].replace(slot, (_, name, kind) =>
    Object.hasOwn(args, name) ? fill[kind](String(args[name])) : UNKNOWN);
}

/** Keeps the listed words of a third-party error text and masks the rest. */
export function scrub(input, words = []) {
  let text = input;
  const runes = [...text];
  const cut = runes.length > values.maxText;
  if (cut) text = runes.slice(0, values.maxText).join("");
  let out = "";
  let last = "";
  let prev = "";
  for (let i = 0; i < text.length;) {
    let token;
    let repl;
    for (const [re, mark] of patterns) {
      const m = at(re, text, i);
      if (!m) continue;
      if (m.startsWith("'") && prev && at(word, prev, 0)) continue;
      if (mark === "<path>" && m.length < 2) continue;
      [token, repl] = [m, mark];
      break;
    }
    if (!token) {
      token = at(word, text, i);
      if (token) {
        repl = scrubWord(token, last, words);
        last = token.toLowerCase();
      } else {
        token = String.fromCodePoint(text.codePointAt(i));
        if (PUNCTUATION.includes(token)) repl = token;
        else repl = " \t\r\n".includes(token) ? " " : UNKNOWN;
      }
    }
    out += repl;
    prev = [...token].at(-1);
    i += token.length;
  }
  const s = out.replace(/<\?>(?: <\?>)+/g, UNKNOWN);
  return cut ? `${s}…` : s;
}

function scrubWord(w, previous, extra) {
  const l = w.toLowerCase();
  if (/^[0-9]+$/.test(w)) return w.length <= 5 && values.keepAfter.includes(previous) ? w : "0".repeat(w.length);
  return values.vocabulary.includes(l) || extra.includes(l) ? w : UNKNOWN;
}

/** Code locations from an error's stack: no message, host or argument. */
export function frames(stack = "") {
  const out = [];
  for (const line of stack.split("\n")) {
    const m = /^\s*at (?:(.+?) \()?(.+?):([0-9]+):[0-9]+\)?$/.exec(line) ?? /^([^@\n]*)@(.+?):([0-9]+):[0-9]+$/.exec(line);
    if (!m || out.length === MAX_FRAMES) continue;
    const file = m[2].replace(/^[a-z-]+:\/\/[^/]*/i, "").split(/[?#]/)[0].split(/[/\\]/).slice(-3).join("/");
    const func = /^[\w$.<> [\]]{1,80}$/.test(m[1] ?? "") ? m[1] : UNKNOWN;
    out.push({ func, file, line: Number(m[3]) });
  }
  return out;
}

/** Steps of one request, enough to replay it; the id belongs to no person. */
export function trail(registry) {
  const start = Date.now();
  const t = {
    id: crypto.randomUUID().replaceAll("-", ""),
    steps: [],
    add(code, args) {
      const known = Object.hasOwn(registry, code) ? code : UNKNOWN;
      t.steps.push({ code: known, message: render(registry, known, args), ms: Date.now() - start });
      if (t.steps.length > MAX_STEPS) t.steps.shift();
    },
  };
  return t;
}

/** The only OpenTelemetry attributes to set for a failure. */
export function attributes(registry, code, { args, cause, trail: t, words } = {}) {
  const known = Object.hasOwn(registry, code);
  const a = { "error.code": known ? code : UNKNOWN, "error.message": render(registry, code, args) };
  const stack = (cause?.stack ? cause : new Error()).stack;
  a["exception.stacktrace"] = frames(stack).map((f) => `at ${f.func} (${f.file}:${f.line})`).join("\n");
  if (cause) {
    a["exception.type"] = /^\w{1,60}$/.test(cause.name) ? cause.name : UNKNOWN;
    a["exception.message"] = scrub(String(cause.message ?? cause), words);
  }
  if (t) {
    a["app.trail.id"] = t.id;
    a["app.trail.steps"] = t.steps.map((s) => `+${s.ms}ms ${s.code} ${s.message}`).join("\n");
  }
  return a;
}
