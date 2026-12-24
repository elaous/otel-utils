"""Feeds random inputs to the three ports and fails on any difference."""

import json
import random
import subprocess
import sys
from pathlib import Path

ROOT = Path(__file__).resolve().parents[1]
sys.path.insert(0, str(ROOT / "python"))

from otel_utils import report, shape  # noqa: E402

ATOMS = [*"0123456789", *".,;:/\\-+()[]'\"`=<>!?@ $€_", "R$", "US$", "BRL", "USD", "\u00a0", "\u202f", "\u2009",
         "\t", "\n", "’", "−", "١", "２", "²", "a", "b", "z", "ã", "ß", "И", "ы", "α", "中", "か", "한", "ก", "ש",
         "م", "क", "\u0301", "😀", "T", "Z", "am", "PM", "pt-BR", "en_US", "status ", "error ", "can't ", "://",
         "maria", "2026", "12", "24", "İ", "Ａ", "ﾊ", "々", "ª", "-u-", "p.m.", "code ", "exit ",
         "kr.", "R ", "￥"]


def inputs(n, seed):
    rnd = random.Random(seed)
    out = []
    for _ in range(n):
        out.append("".join(rnd.choice(ATOMS) for _ in range(rnd.randint(0, 14))))
    cases = json.loads((ROOT / "spec" / "shapes.json").read_text(encoding="utf-8"))
    for kind in cases.values():
        for given, _ in kind:
            out.append(given)
            out += [given.replace("1", rnd.choice("0123456789")) + rnd.choice(ATOMS) for _ in range(5)]
    return out


def run(cmd, data):
    done = subprocess.run(cmd, cwd=ROOT, input=json.dumps(data), capture_output=True, text=True, check=True)
    return json.loads(done.stdout)


def main():
    seed = int(sys.argv[1]) if len(sys.argv) > 1 else 1
    data = inputs(60000, seed)
    fns = [shape.number, shape.money, shape.date, shape.language, shape.locale, shape.script, report.scrub]
    results = {
        "go": run(["go", "run", "./internal/portcheck"], data),
        "js": run(["node", "scripts/portcheck.mjs"], data),
        "python": [[f(s) for f in fns] for s in data],
    }
    bad = [i for i in range(len(data)) if not results["go"][i] == results["js"][i] == results["python"][i]]
    for i in bad[:8]:
        print(repr(data[i]))
        for name, r in results.items():
            diff = {fns[k].__name__: v for k, v in enumerate(r[i]) if v != results["go"][i][k] or name == "go"
                    and any(results[o][i][k] != v for o in results)}
            print("   ", name, diff)
    print(f"{len(data)} inputs, {len(bad)} differences")
    sys.exit(1 if bad else 0)


if __name__ == "__main__":
    main()
