# otel-utils

Public repo: tests and examples MUST use made-up values. The owner picks the license.

- Test: `./scripts/test.sh` (needs Go, Node 22, Python 3.10+).
- `spec/` is the source of truth: values and cases are shared by the Go, TypeScript and Python ports.
- A behaviour change MUST land in all three ports with a case in `spec/`.
- After modifying code, run `graphify update .`; keep `graphify-out/` uncommitted until the last PR before a release.
- Deliver by PR with one independent review, then merge when clean.
