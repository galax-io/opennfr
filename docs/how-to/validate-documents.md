# How to validate OpenNFR documents

Validate `RequirementSet` and `EvaluationReport` documents before committing or consuming them in CI.

## Prerequisites

Install the tools required by the repository gate:

- [`jv`](https://github.com/santhosh-tekuri/jsonschema) (`santhosh-tekuri/jsonschema/cmd/jv`) for JSON Schema Draft 2020-12 validation
- [`yq`](https://github.com/mikefarah/yq) (`mikefarah/yq` v4) for YAML-to-JSON conversion
- `jq`, `awk`, `git`, and `base64`

## Validate a standalone document with `jv`

When you only have the schema file and your YAML document, pass the matching schema to `jv`:

```bash
jv schema/opennfr.io/v1/requirementset.schema.json my-requirements.yaml
jv schema/opennfr.io/v1/evaluationreport.schema.json my-report.yaml
```

`jv` exits non-zero when validation fails. Look up common `jv` error messages in [the `RequirementSet` reference](../reference/requirement-set.md#schema-validation-messages-jv).

## Keep YAML 1-to-1 convertible to JSON

If you write YAML documents, keep them strictly representable in JSON so schema validation and downstream JSON consumers agree:

- Do not use YAML anchors (`&name`) or aliases (`*name`).
- Do not use YAML merge keys (`<<`) or literal `"<<"` mapping keys.
- Quote date-like scalars such as `"2026-12-21"` so YAML does not parse them as `!!timestamp`.
- Do not use `.nan`, `.inf`, or `-.inf` floats.
- Quote numeric mapping keys (for example `"200"` instead of `200`).

## Run the full repository gate

When working inside a clone of the OpenNFR repository, run:

```bash
bash scripts/verify.sh
```

`scripts/verify.sh` checks:

1. YAML-to-JSON invariants on every file in `examples/`.
2. JSON Schema validation of all `examples/` against `RequirementSet` and `EvaluationReport`.
3. Predicate identity uniqueness (`name // aggregation`) inside `RequirementSet` documents, run guards included.
4. Roll-up, guard propagation, and cross-document `RequirementSet` consistency (requirement names and run guards) on `EvaluationReport` documents.
5. Table formatting, markdown links, `ideas/` isolation, and English-only text across documentation.
