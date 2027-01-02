# How-to Guides

Steps for one task with OpenNFR documents; consult the [Reference](../reference/index.md) for exhaustive field rules and target matrices.

## Authoring documents

- **[How to express latency, error-rate, and load-guard requirements](express-requirements.md)** — Select requests or groups, write latency and error predicates, and add whole-run load guards in a `RequirementSet`.
- **[How to record post-run load-test results](record-evaluation-results.md)** — Emit an `EvaluationReport` with evaluator provenance, per-path outcomes, `not-assertable` reasons, and guard propagation.

## Using documents

- **[How to validate OpenNFR documents](validate-documents.md)** — Check documents with `jv` or the Go SDK and keep YAML convertible to JSON.
- **[How to check requirements in a Gatling run](check-with-gatling.md)** — Pass or fail a run by a `RequirementSet`, on your machine and in CI, with `gatling-picatinny`.
- **[How to read and write OpenNFR documents in Go](read-and-write-in-go.md)** — Decode, check and encode both documents with the Go SDK.
