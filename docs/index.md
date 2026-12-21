# OpenNFR Documentation

OpenNFR is an open, tool-agnostic format for load testing requirements (`RequirementSet`) and post-run evaluation results (`EvaluationReport`). The schemas in [`schema/`](../schema/) define the normative contract, [`examples/`](../examples/) holds the validated corpus, and [`GLOSSARY.md`](../GLOSSARY.md) defines the vocabulary and rejected alternatives.

> **Current scope:** This repository ships schemas, a validated example corpus, target capability specifications, and a schema/corpus gate (`bash scripts/verify.sh`). It does not yet contain a renderer or evaluator implementation.

## How this documentation is organized

- **[Tutorials](tutorials/index.md)** — Step-by-step hands-on lessons taking you from an empty YAML file to a validated `RequirementSet`.
- **[How-to guides](how-to/index.md)** — Goal-oriented recipes for writing `RequirementSet` files, recording `EvaluationReport` results, and validating documents with `jv` and `scripts/verify.sh`.
- **[Reference](reference/index.md)** — Authoritative field-by-field specifications for `RequirementSet`, `EvaluationReport`, units and metric names, and target capability boundaries for Gatling and JMeter.
- **[Explanation](explanation/index.md)** — Background on the problem OpenNFR addresses, design trade-offs, vocabulary and vantage-point rules, and format boundaries.

## Supporting resources

- **[Glossary](../GLOSSARY.md)** — Normative definitions for every format term, with the alternatives that were rejected.
- **[Examples](../examples/)** — Validated YAML documents covering both `RequirementSet` and `EvaluationReport`.
- **[Contributing](../CONTRIBUTING.md)** — How to propose vocabulary or schema changes and add examples.
