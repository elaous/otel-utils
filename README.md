# otel-utils

Debugging telemetry with no user values, for Go, TypeScript and Python. It tells you how a
value was written and where the code failed, never what was typed.

```
typed value ──> shape ──> "0.000,00"                 ┐
error text  ──> scrub ──> "no row for <?>"           ├─> OpenTelemetry attributes
call stack  ──> code locations (file, line, function)┘
```

| Input (stays put) | Comes out |
|---|---|
| `R$ 1.234,56` | `¤ 0.000,00` |
| `03/04/2026` | `xx/xx/yyyy` |
| `123.456.789-09` in a number field | `other:000.000.000?00` |
| `user maria@example.com not found` | `user <email> not found` |

## Use

An app keeps its messages in one registry: a fixed code and a template with typed
`{name:kind}` slots (`number`, `money`, `date`, `locale`, `currency`).

Go (`go get github.com/elaous/otel-utils`):

```go
var messages = report.Registry{"ORD-001": "quantity {qty:number} is not a whole number"}

e := messages.New("ORD-001", map[string]string{"qty": input}, err, nil)
log.Print(e)          // ORD-001 quantity 0,0 is not a whole number: ... (orders/check.go:42)
e.Attributes()        // set these, and only these, on the OpenTelemetry span or log
```

TypeScript (`ts/`, plain JavaScript modules):

```js
attributes(messages, "ORD-001", { args: { qty: input }, cause: err });
```

Python (`python/`):

```python
attributes(messages, "ORD-001", {"qty": value}, cause=err)
```

A trail records the steps before a failure (up to 50), each a registry code, under a random id
that belongs to no person.

## Rules for callers

- Name, email, phone, ID and address fields MUST NOT be passed as arguments.
- Automatic instrumentation MUST NOT be used beside this: it records addresses, headers and raw
  error text.
- Pass raw third-party errors as the cause, never inside a message.

## Limits

- `scrub` keeps words listed in `spec/values.json` (plus the ones the caller adds). A person's
  name that is also a listed word would pass. Keep common names off the list.
- Words off the list show as `<?>`, so some library errors read thin.
- A digit layout shows how long each part was.
- A JavaScript computed method name that is one plain word still shows as a function name.
- Listed locale and currency codes, and up to three digits after words such as `status`, come
  out as written.
- Spaced dates such as `24. 12. 2026` come out as `other`.

## Vendoring

Copy `spec/` with `ts/` or `python/`: the ports read `spec/values.json` by relative path.

## Tests

`./scripts/test.sh` runs each port against the shared cases in `spec/`, then compares all three on
random inputs. A change to one port MUST keep it green.

## Project

[Contributing](CONTRIBUTING.md) · [Security](SECURITY.md) · [Code of Conduct](CODE_OF_CONDUCT.md) · [Changelog](CHANGELOG.md) · [MIT license](LICENSE)
