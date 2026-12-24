import assert from "node:assert/strict";
import { test } from "node:test";
import errors from "../spec/errors.json" with { type: "json" };
import shapes from "../spec/shapes.json" with { type: "json" };
import * as report from "./report.mjs";
import * as shape from "./shape.mjs";

const valid = { number: shape.validNumber, money: shape.validMoney, date: shape.validDate };

test("shapes match the shared cases", () => {
  for (const [kind, cases] of Object.entries(shapes)) {
    for (const [input, want] of cases) {
      assert.equal(shape[kind](input), want, `${kind}(${JSON.stringify(input)})`);
      assert.ok(valid[kind](want), want);
    }
  }
});

test("scrub and render match the shared cases", () => {
  for (const [input, want] of errors.scrub) assert.equal(report.scrub(input), want, input);
  for (const [code, args, want] of errors.render) assert.equal(report.render(errors.messages, code, args), want);
});

test("codes", () => {
  assert.equal(shape.locale("PT_br"), "pt-BR");
  assert.equal(shape.locale("xx-US"), "other");
  assert.equal(shape.script("привет"), "cyrillic");
});

test("a report has the place and steps but no values", () => {
  const reg = { "ORD-001": "quantity {qty:number} rejected", "STEP-1": "form sent in {loc:locale}" };
  const t = report.trail(reg);
  t.add("STEP-1", { loc: "pt-BR" });
  t.add("maria");
  const a = report.attributes(reg, "ORD-001", { args: { qty: "987654" }, cause: new TypeError("no row for maria"), trail: t });
  const all = Object.values(a).join(" ");
  assert.ok(!all.includes("maria") && !all.includes("987654"), all);
  assert.equal(a["exception.message"], "no row for <?>");
  assert.match(a["exception.stacktrace"], /ts\/test\.mjs:\d+/);
  assert.match(a["app.trail.steps"], /STEP-1 form sent in pt-BR/);
  assert.equal(report.frames("    at maria (https://x.test/a/b/c/d.js?q=1:3:4)")[0].file, "d.js");
});

test("stacks give code places only", () => {
  const reg = { A: "a" };
  const fake = new Error("bad row\n    at Maria Silva (123.456.789-09:4111:1)\nmaria@token.example.com:99:1");
  for (const cause of [fake, new Error("ssh maria@10.0.0.12:22:5"), Object.assign(new Error("x"), { name: "12345678909" })]) {
    assert.ok(!/Maria|maria|123|10\.0/.test(Object.values(report.attributes(reg, "A", { cause })).join(" ")));
  }
  assert.equal(report.codePath("https://shop.com/customers/maria@example.com"), "<?>");
  assert.equal(report.codePath("https://shop.com/reset/tok_9f8a/app.js?x=1"), "app.js");
  assert.equal(report.codePath("data:text/javascript,let x='maria'"), "<?>");
  assert.equal(report.frames("Error\n    at async https://shop.com/app.js:1:2")[0].file, "app.js");
  for (const [input, want] of errors.files) assert.equal(report.codePath(input), want, input);
  const t0 = Date.now();
  report.frames(`at ${" (:1".repeat(100000)}!`);
  assert.ok(Date.now() - t0 < 500);
  assert.match(report.attributes(reg, "A")["exception.stacktrace"], /^at [^\n]*test\.mjs/);
  report.attributes(reg, "A", { args: null, cause: Object.create(null) });
  report.trail(reg).add("A", null);
  assert.equal(report.scrub("Stripe down", "Stripe"), "Stripe down");
  assert.equal(shape.locale("en-u-ca-gregory"), "en");
});
