# Security policy

## Supported versions

There are no tagged releases yet. Security fixes MUST target the `main` branch only.

## Reporting a vulnerability

Reporters MUST NOT open a public issue or pull request for a vulnerability.

Use GitHub private vulnerability reporting: open the repository's **Security** tab, choose
**Report a vulnerability**, and describe the problem. This creates a private security advisory visible only to
the maintainers and you.

A report SHOULD include:

- the affected version or commit;
- steps to reproduce, using made-up values only;
- what came out that should not have.

The maintainers will try to acknowledge a report within 7 days and to agree on a fix and disclosure date with you.
Reporters SHOULD allow time for a fix before disclosing publicly.

## Scope

In scope: the Go, TypeScript and Python code in this repository, above all any input that makes a typed value,
name or address appear in a shape, a scrubbed message, a code location or an attribute. The limits listed in the
[README](README.md#limits) are known.
