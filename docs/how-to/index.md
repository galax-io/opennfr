# How-to Guides

Task-oriented guides for authoring and validating OpenNFR YAML documents. Use these guides when you have a concrete requirement or evaluation result to express; consult the [Reference](../reference/index.md) for exhaustive field rules and target matrices.

## Authoring documents

- **[How to express latency, error-rate, and load-guard requirements](express-requirements.md)** — Select requests or groups, write latency and error predicates, and add whole-run load guards in a `RequirementSet`.
- **[How to record post-run load-test results](record-evaluation-results.md)** — Emit an `EvaluationReport` with evaluator provenance, per-path outcomes, `not-assertable` reasons, and guard propagation.

## Validating documents

- **[How to validate OpenNFR documents](validate-documents.md)** — Check standalone documents with `jv`, avoid YAML-to-JSON portability pitfalls, and run the repository gate `bash scripts/verify.sh`.
