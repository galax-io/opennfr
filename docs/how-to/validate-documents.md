# How to validate OpenNFR documents

Validate `RequirementSet` and `EvaluationReport` documents before committing or consuming them in CI.

## Prerequisites

- [`jv`](https://github.com/santhosh-tekuri/jsonschema), a JSON Schema validator that reads YAML and JSON: `go install github.com/santhosh-tekuri/jsonschema/cmd/jv@v0.7.0`

## Validate a document with `jv`

Pass the schema of your kind of document, taken from a release, and then the document:

```bash
BASE=https://raw.githubusercontent.com/galax-io/opennfr/v0.20.0/schema/opennfr.io/v1
jv "$BASE/requirementset.schema.json" my-requirements.yaml
jv "$BASE/evaluationreport.schema.json" my-report.yaml
```

`jv` exits non-zero when validation fails. Look up common `jv` error messages in [the `RequirementSet` reference](../reference/requirement-set.md#schema-validation-messages-jv).

## Keep YAML 1-to-1 convertible to JSON

If you write YAML documents, keep them strictly representable in JSON so schema validation and downstream JSON consumers agree:

- Do not use YAML anchors (`&name`) or aliases (`*name`).
- Do not use YAML merge keys (`<<`) or literal `"<<"` mapping keys.
- Quote date-like scalars such as `"2026-12-21"` so YAML does not parse them as `!!timestamp`.
- Do not use `.nan`, `.inf`, or `-.inf` floats.
- Quote numeric mapping keys (for example `"200"` instead of `200`).

## Check the rules a schema cannot express

A schema check alone accepts a document with two predicates of one identity, or a report whose outcomes do not roll up. The [Go SDK](read-and-write-in-go.md) checks these, and whether a report belongs to its set. [What is checked](../../sdk/go/README.md#checks) lists the rules.
