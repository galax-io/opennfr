# OpenNFR

**One format for load testing requirements and post-run evaluation results, written once and naming no tool.**

A performance requirement — *"checkout answers within 500 ms and fewer than 5 % of its requests fail"* — outlives every tool that ever checks it. OpenNFR captures requirements (`RequirementSet`) and post-run evaluation results (`EvaluationReport`) in JSON Schema Draft 2020-12 documents built on OpenTelemetry vocabulary and explicit `loadtest.*` extensions.

## What exists

| Artifact | Purpose |
|---|---|
| **The schemas** | [`schema/opennfr.io/v1/requirementset.schema.json`](schema/opennfr.io/v1/requirementset.schema.json) and [`schema/opennfr.io/v1/evaluationreport.schema.json`](schema/opennfr.io/v1/evaluationreport.schema.json) ([JSON Schema Draft 2020-12](https://json-schema.org/draft/2020-12/schema)) |
| **A validated corpus** | [`examples/`](examples/) — validated YAML examples for both `RequirementSet` and `EvaluationReport` |
| **A validation gate** | `bash scripts/verify.sh` — validates schemas (`jv`), YAML-to-JSON invariants (`yq` + `jq`), predicate identity, report roll-up rules, conformance cases, documentation tables, links, and English text |
| **Conformance cases** | [`conformance/`](conformance/README.md) — documents every implementation must accept or refuse alike |
| **A Go SDK** | [`sdk/go/`](sdk/go/README.md) — reads, checks and writes both documents |

**What does not exist:** nothing renders or evaluates a document in this repository yet. There is no renderer that turns a `RequirementSet` into a load generator's native assertions, no evaluator, and no SDK in a language other than Go. You can write a requirement or an evaluation report, validate it, review it, and keep it in version control; you cannot yet execute it from this repository.

`ideas/` holds ideas — constructs the format does not have. Nothing here links into it.

## Quick look

This is [`examples/one-request-is-fast.yaml`](examples/one-request-is-fast.yaml), the smallest `RequirementSet` the schema accepts:

```yaml
apiVersion: opennfr.io/v1
kind: RequirementSet
metadata:
  name: checkout-perf

spec:
  requirements:
    - name: checkout
      displayName: Checkout responds quickly
      selector:
        loadtest.request.name: POST /checkout
      criteria:
        - metric: loadtest.request.duration
          aggregation: p95
          op: lte
          threshold: 500
          unit: ms
```

Read it as one sentence: *of the ungrouped requests recorded as `POST /checkout`, the 95th percentile of `loadtest.request.duration` must be at most 500 ms.* No tool is named anywhere in the document.

Validate documents standalone with [`jv`](https://github.com/santhosh-tekuri/jsonschema) or run the repository gate:

```bash
jv schema/opennfr.io/v1/requirementset.schema.json examples/one-request-is-fast.yaml
jv schema/opennfr.io/v1/evaluationreport.schema.json examples/nightly-soak-report.yaml
bash scripts/verify.sh
```

## Documentation

Start at the **[documentation home](docs/index.md)**:

- **[Tutorials](docs/tutorials/index.md)** — Step-by-step lesson taking you from an empty YAML file to a validated `RequirementSet` with a guard and criteria.
- **[How-to guides](docs/how-to/index.md)** — Goal-oriented recipes for writing `RequirementSet` requirements, recording `EvaluationReport` results, and validating YAML documents.
- **[Reference](docs/reference/index.md)** — Complete field specifications for `RequirementSet` and `EvaluationReport`, the closed `unit` and canonical metric tables, and target capability descriptions for Gatling and JMeter.
- **[Explanation](docs/explanation/index.md)** — Design rationale, comparison against surveyed formats, vantage-point and vocabulary rules, and current format boundaries.

## Repository map

| Resource | Role |
|---|---|
| [`docs/index.md`](docs/index.md) | Full user documentation |
| [`GLOSSARY.md`](GLOSSARY.md) | Normative vocabulary and rejected alternatives |
| [`CONTRIBUTING.md`](CONTRIBUTING.md) | How to propose vocabulary, schema, or example changes |
| [`examples/`](examples/) | Validated `RequirementSet` and `EvaluationReport` documents |
| [`conformance/`](conformance/README.md) | Valid and invalid documents shared by the gate and the SDKs |
| [`sdk/go/`](sdk/go/README.md) | The Go SDK |
| `ideas/` | Parked proposals not in the format (never linked from docs) |

## License

[Apache License 2.0](LICENSE)
