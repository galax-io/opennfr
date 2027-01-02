# Contributing

Arguments are as welcome as pull requests. Most useful: a real requirement the format cannot
express, a reason one of its decisions is wrong, and better names — the vocabulary is deliberately
narrow and every added word is a cost paid by every reader.

## Where things live

| | |
|---|---|
| [README.md](README.md) | overview and quick start |
| [docs/index.md](docs/index.md) | the format documentation: tutorials, how-to guides, reference, and explanation |
| [`schema/`](schema/) | the JSON Schemas — what actually decides |
| [`examples/`](examples/) | validated documents; the gate fails if one stops validating |
| [GLOSSARY.md](GLOSSARY.md) | the terms, each with the alternative that was rejected |
| `ideas/` | **ideas** — constructs the format does not have. Nothing here links into it |

## How an idea becomes part of the format

```
an idea in ideas/  ->  argued in an issue  ->  a GLOSSARY.md entry with a rejected
alternative  ->  the schema  ->  the idea's note is deleted
```

**The last step is not optional.** A note that has become a rule is a second source for one
decision, and two sources drift — which is the failure this format exists to prevent, applied to
the repository that defines it. What survives the deletion is the glossary entry's *Rejected*
line, or the schema itself. What is deleted is the duplicate, never the argument.

Two surfaces need the argument in an issue before any file changes: an OpenTelemetry name the
format borrows, and a field name that appears in a published example. Both are things a
downstream consumer breaks on.

## Proposing a change

1. Open an issue and argue it. For a naming change, say what the current term gets wrong; for a
   new construct, say what case the format cannot express today.
2. Branch from `main`. One concern per pull request — a change to the format and a tidy-up of the
   prose are two.
3. `bash scripts/verify.sh` must pass. It needs `jv`, `yq` (mikefarah/yq v4), `jq`, `awk` (GNU or BSD, not `mawk`), `git` and `base64`,
   and checks the examples, the [conformance cases](conformance/README.md), the schemas, and the tables, links
   and English text of the documentation. A change to the rules also needs `go test ./...` in `sdk/go/`.
   When you change a script or a hook, run its suite too: `bash scripts/<name>_test.sh`. Turn the
   hooks on once per clone: `brew install lefthook shfmt`, then `scripts/install-hooks.sh`.
4. Open the pull request against `main` and link the issue it closes.

## Adding an example

An example must be a **case** — a question somebody actually has — not a listing of available
fields. A `RequirementSet` example must also be runnable: every predicate has to be assertable by
a real load generator, which today means Gatling. [Gatling Target Reference](docs/reference/gatling.md) says what Gatling can
reach (nothing checks this automatically). An
`EvaluationReport` example shows a realistic post-run evaluation produced against a
`RequirementSet`.

The format is deliberately wider than the corpus. `http.route`, `sum` and `neq` are valid and no
`RequirementSet` example uses them, because nothing available can run them yet.
