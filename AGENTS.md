# OpenNFR — Agent Guide

An open, tool-agnostic format for load testing requirements. One JSON Schema, a validated corpus, and one document describing every field. Consumers will be load-test adapters and CI backends; the vocabulary and the OpenTelemetry names it borrows are the compatibility surface. The format is minimally usable — a schema, a corpus and a gate — and nothing renders or evaluates yet. Nothing is stable yet.

## Role

Principal Engineer: format and specification design, load testing, observability. The principles of this repository are in `.specify/memory/constitution.md`.

## Stack

No application code. One JSON Schema (`schema/opennfr.io/v1/requirementset.schema.json`), documents validated against it in `examples/`, markdown, and a gate in bash and Python (run through `uv`). A Go reference implementation is anticipated but not started; constructs are already screened for whether they decode without a custom unmarshaler.

## Commands

```bash
# hooks         scripts/install-hooks.sh once per clone (brew install lefthook shfmt ruff); the hook runs lefthook.yml, CI checks the same
# release-check bash scripts/verify.sh
# test          rc=0; for t in scripts/*_test.sh .githooks/*_test.sh; do bash "$t" || rc=1; done; [ "$rc" = 0 ]
```

A change is done when the tests above pass and the jobs of `lefthook.yml`, the formatters and linters, find nothing; run them by hand where the hook does not run. The `# release-check` lines are what the release checks besides: run one when the change touches what it checks.

## Structure

`README.md` -> the format: what it is, every field, and what a target can actually assert; `schema/` -> the schema, which decides; `examples/` -> the validated corpus; `GLOSSARY.md` -> the terms; `CONTRIBUTING.md` -> how to propose a change; `scripts/` -> the gate (`verify.sh`) and what it shares (`mdlinks.py`, `identity.py`); `docs/ideas.md` -> constructs the format does not have; `specs/` -> spec-kit working dir, read as history. One file there is not history and says so in its own text: `specs/004-strip-to-schema/contracts/gatling-reach.md` is a redirect, kept only so the links written to it keep resolving.

## Architecture

The schema decides; `README.md` explains it, and is the only document that describes a field or states what a target can assert — a second target is a second section there, not a second file. `GLOSSARY.md` defines the terms the schema carries. Compatibility-sensitive: any OpenTelemetry semantic convention name borrowed by the format, and any field name that appears in a published example.

## Test Model

The test rules are the constitution's Principle III; this is how each layer runs.

| Layer | What it covers | Run |
|---|---|---|
| gate | the published documents: `scripts/verify.sh` | `bash scripts/verify.sh` |
| shell | hermetic bash suites of the scripts and hooks, `scripts/*_test.sh` and `.githooks/*_test.sh` | `bash <suite>_test.sh` |

`scripts/verify.sh` validates every document in `examples/` against `schema/opennfr.io/v1/`, probes that the schema still rejects what it must, checks each predicate matches a row of the Gatling capability table exactly, rejects YAML that cannot map onto JSON (anchors, aliases, merge keys, non-finite numbers), and checks that links resolve, that `docs/` is markdown-only with every idea stating its condition and nothing outside linking in, and that every file stayed English. It needs `uv`, which brings `pyyaml` and `jsonschema`. `examples/` is the validated corpus and the only place documents are published.

## Boundaries

**Always:** preserve backward compat for published public APIs and any downstream consumers. `schema/` decides the format, `GLOSSARY.md` = vocabulary truth, `.github/workflows/` = CI/release truth. Run Python only through `uv`/`uvx` (`uv run --no-project python -I script.py`), never bare `python3`, `pip` or a hand-made venv; in CI `astral-sh/setup-uv`, pinned by commit and with `version:`.

**Ask first**, when the task or its spec does not already say so: a new or upgraded dependency, a breaking change of a published API or a serialized format, a change of how a release is built or published, a licence change, a change of an OpenTelemetry name the format borrows or of a field name in a published example. Others depend on these, and a published version cannot be taken back. With no one to answer, leave that part undone and say so in the answer.

**Never:** link into `docs/` from outside it (name the path in a code span); weaken a check of `scripts/verify.sh` to make a change pass.

## Release

The maintainer releases from `galax-io/galaxio-sdlc-backlog` (BCKLG-1297): `scripts/release-build.sh <milestone>` for the
release of a business milestone, the next minor `vX.Y.0`, or `scripts/release.sh opennfr [vX.Y.Z]` for this repository alone;
a patch is tagged on `release/X.Y.0` after a cherry-pick. Both require the checks of CI green on the commit they tag and
then push the tag. The pushed `vX.Y.Z` tag starts `release.yml`: it refuses a tag that is not on `main` or `release/X.Y.0`
and makes the GitHub Release with git-cliff's notes. A tag starts the `release.yml` of the commit it names, so a
`release/X.Y.0` cut before this workflow had its tag trigger gets `release.yml` and `cliff.toml` cherry-picked first. A
publication that did not finish is started again by hand: `release.yml` with the existing tag.

What a release publishes: a GitHub Release only, nothing goes to a registry yet; its notes come from git-cliff (`cliff.toml`).
