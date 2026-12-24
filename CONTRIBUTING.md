# Contributing to otel-utils

Participation is governed by the [Code of Conduct](CODE_OF_CONDUCT.md). Contributions are accepted under the
[MIT license](LICENSE).

## Before you start

- Open an issue before a large change so the direction can be agreed first.
- Vulnerabilities MUST be reported privately, see [SECURITY.md](SECURITY.md).
- Issues, tests and examples MUST use made-up values, never real names, addresses or ids.

## Development setup

Go 1.26, Node 22 and Python 3.10 or later. There are no third-party dependencies.

```bash
./scripts/test.sh
```

## Pull requests

- `spec/` is the source of truth for values and cases shared by the three ports.
- A behaviour change MUST land in all three ports with a case in `spec/`.
- `./scripts/test.sh` MUST pass.
- Commit subjects MUST be imperative ("Add X", not "Added X").
- Comments MAY be added only for behaviour a careful reader would not expect.
