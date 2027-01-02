# OpenNFR — Agent Guide

An open, tool-agnostic format for load testing requirements and post-run evaluation results. Two JSON Schemas (`RequirementSet` and `EvaluationReport`), a validated corpus, and documentation (`README.md` and `docs/`) describing every field. Consumers will be load-test adapters, post-run evaluators, and CI backends; the vocabulary and the OpenTelemetry names it borrows are the compatibility surface. The format is minimally usable — schemas, a corpus and a gate — and language SDKs live under `sdk/<lang>/`, the Go SDK first. Nothing is stable yet.

## Role

Principal Engineer: format and specification design, load testing, observability. The principles of this repository are in `.specify/memory/constitution.md`.

## Stack

Two JSON Schemas (`schema/opennfr.io/v1/requirementset.schema.json` and `schema/opennfr.io/v1/evaluationreport.schema.json`), documents validated against them in `examples/`, markdown, a gate in bash using standard CLI tools (`jv`, `yq`, `jq`, `awk` — no Go or Python in the gate), and authorized language SDKs under `sdk/<lang>/` (`sdk/go/` for Go, with `sdk/jvm/`, `sdk/python/`, and future languages following the same layout). Constructs are screened for whether they decode without a custom unmarshaler.

## Structure

`README.md` and `docs/` -> the format documentation: what it is, every field, `EvaluationReport`, and what a target can actually assert; `schema/` -> the schemas, which decide; `examples/` -> the validated corpus; `conformance/` -> valid and invalid documents the gate and every SDK judge alike; `sdk/` -> per-language SDKs, one directory per language (`sdk/go/` for the Go module `github.com/galax-io/opennfr/sdk/go`, `sdk/jvm/` for JVM artifacts, `sdk/python/` for the Python package), keeping the repository root language-agnostic; `GLOSSARY.md` -> the terms; `CONTRIBUTING.md` -> how to propose a change; `scripts/` -> the gate (`verify.sh`) and its test suites; `ideas/ideas.md` -> constructs the format does not have; `specs/` -> spec-kit working dir, read as history. One file there is not history and says so in its own text: `specs/004-strip-to-schema/contracts/gatling-reach.md` is a redirect, kept only so the links written to it keep resolving.

## Architecture

The schema decides; `README.md` and `docs/` explain it, keeping each field description and target reach statement in one place so copies do not drift — a second target is a second section, not a second copy. `GLOSSARY.md` defines the terms the schema carries. Compatibility-sensitive: any OpenTelemetry semantic convention name borrowed by the format, and any field name that appears in a published example.

**Route 1 constraint for SDKs (Constitution Principle VI):** every SDK under `sdk/<lang>/` MUST read target capabilities (reach) from the repository's single machine-readable target description data rather than encoding target-specific reach rules or capability tables in application code. An SDK that decides reach in code becomes a second target description and violates Principle VI.

## Test Model

The test rules are the constitution's Principle III; this is what each layer covers.

| Layer | What it covers |
|---|---|
| gate | the published documents and the conformance cases, by `scripts/verify.sh` |
| unit and fuzz | `sdk/go/`, which runs the conformance cases: `go test ./...` |
| shell | hermetic bash suites of the scripts and hooks, `scripts/*_test.sh` and `.githooks/*_test.sh` |

`scripts/verify.sh` validates every document in `examples/` against its `schema/opennfr.io/v1/` schema (`RequirementSet` or `EvaluationReport`) with `jv`, checks YAML-to-JSON invariants with `yq` and `jq` (plus self-tests), runs `identity`, `report`, and cross-document semantic checks and self-tests in `jq`, validates root and embedded (`$defs` and inline object) schema examples, checks parity of shared `$defs`, probes that both schemas still reject what they must, checks GFM tables across `README.md` and `docs/`, markdown links (including reference definitions), `ideas/` isolation, and English-only text with `awk`. It needs `jv` (`github.com/santhosh-tekuri/jsonschema/cmd/jv`), `yq` (`mikefarah/yq` v4), and `jq`. It accepts every case of `conformance/*/valid/` and refuses every case of `conformance/*/invalid/`. Automated target-reach checking (Gatling capability tables) does not exist yet and is not duplicated in bash. `examples/` is the validated corpus and the only place documents are published. Build and verification commands live in `.ai-sdlc/verification.yaml` (not in `AGENTS.md`, per `scripts/check-rules.sh`), running `bash scripts/verify.sh` and the tests of `sdk/go/` on `golang:1.26-trixie`. Each SDK under `sdk/<lang>/` adds its language test command to `.ai-sdlc/verification.yaml` and CI.

## Boundaries

**Always:** preserve backward compat for published public APIs and any downstream consumers. `schema/` decides the format, `GLOSSARY.md` = vocabulary truth, `.github/workflows/` = CI/release truth. Use standard CLI tools (`jv`, `yq`, `jq`, `awk`) for validation scripts; do not introduce Python or custom application code into the gate.

**Ask first**, when the task or its spec does not already say so: a new or upgraded dependency, a breaking change of a published API or a serialized format, a change of how a release is built or published, a licence change, a change of an OpenTelemetry name the format borrows or of a field name in a published example. Others depend on these, and a published version cannot be taken back. With no one to answer, leave that part undone and say so in the answer.

**Never:** link into `ideas/` from outside it (name the path in a code span); encode target reach or tool-capability tables in SDK code instead of reading the machine-readable target description (Principle VI); weaken a check of `scripts/verify.sh` to make a change pass; write explanatory comments inside function, method, or test bodies (comments are strictly for package/declaration documentation and mandatory tool directives); when changing code that holds such a comment, remove it and rework the code it excuses.

## Release

The maintainer releases from `galax-io/galaxio-sdlc-backlog` (BCKLG-1297): `scripts/release-build.sh <milestone>` for the
release of a business milestone, the next minor `vX.Y.0`, or `scripts/release.sh opennfr [vX.Y.Z]` for this repository alone;
a patch is tagged on `release/X.Y.0` after a cherry-pick. Both require the checks of CI green on the commit they tag and
then push the tag. The pushed `vX.Y.Z` tag starts `release.yml`: it refuses a tag that is not on `main` or `release/X.Y.0`
and makes the GitHub Release with git-cliff's notes. A tag starts the `release.yml` of the commit it names, so a
`release/X.Y.0` cut before this workflow had its tag trigger gets `release.yml` and `cliff.toml` cherry-picked first. A
publication that did not finish is started again by hand: `release.yml` with the existing tag.

What a release publishes: a GitHub Release only, nothing goes to a registry yet; its notes come from git-cliff (`cliff.toml`).
