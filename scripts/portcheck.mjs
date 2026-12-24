import { readFileSync } from "node:fs";
import { scrub } from "../ts/report.mjs";
import * as shape from "../ts/shape.mjs";

const inputs = JSON.parse(readFileSync(0, "utf8"));
process.stdout.write(JSON.stringify(inputs.map((s) =>
  [shape.number, shape.money, shape.date, shape.language, shape.locale, shape.script, scrub].map((f) => f(s)))));
