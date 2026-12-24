import json
import unittest
from pathlib import Path

from otel_utils import report, shape

SPEC = Path(__file__).parents[2] / "spec"


def load(name):
    return json.loads((SPEC / name).read_text(encoding="utf-8"))


class Cases(unittest.TestCase):
    def test_shapes_match_the_shared_cases(self):
        valid = {"number": shape.valid_number, "money": shape.valid_money, "date": shape.valid_date}
        for kind, cases in load("shapes.json").items():
            for given, want in cases:
                self.assertEqual(getattr(shape, kind)(given), want, f"{kind}({given!r})")
                self.assertTrue(valid[kind](want), want)

    def test_scrub_and_render_match_the_shared_cases(self):
        errors = load("errors.json")
        for given, want in errors["scrub"]:
            self.assertEqual(report.scrub(given), want, given)
        for code, args, want in errors["render"]:
            self.assertEqual(report.render(errors["messages"], code, args), want)

    def test_codes(self):
        self.assertEqual(shape.locale("PT_br"), "pt-BR")
        self.assertEqual(shape.locale("xx-US"), "other")
        self.assertEqual(shape.script("привет"), "cyrillic")

    def test_a_report_has_the_place_and_steps_but_no_values(self):
        reg = {"ORD-001": "quantity {qty:number} rejected", "STEP-1": "form sent in {loc:locale}"}
        trail = report.Trail(reg)
        trail.add("STEP-1", {"loc": "pt-BR"})
        trail.add("maria")
        try:
            raise ValueError("no row for maria")
        except ValueError as cause:
            a = report.attributes(reg, "ORD-001", {"qty": "987654"}, cause, trail)
        joined = " ".join(a.values())
        self.assertNotIn("maria", joined)
        self.assertNotIn("987654", joined)
        self.assertEqual(a["exception.message"], "no row for <?>")
        self.assertIn("tests/test_cases.py:", a["exception.stacktrace"])
        self.assertIn("STEP-1 form sent in pt-BR", a["app.trail.steps"])


if __name__ == "__main__":
    unittest.main()
