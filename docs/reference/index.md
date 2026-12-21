# Reference

Normative technical descriptions of OpenNFR's schemas, vocabulary, and target capability boundaries. For design rationale behind these rules, see [Explanation](../explanation/index.md); for task-oriented instructions, see [How-to Guides](../how-to/index.md).

## Schemas and vocabulary

- **[`RequirementSet` Reference](requirement-set.md)** — Envelope, `metadata`, `requirement`, `selector` matching and quantification rules, `predicate` composition rules, identity uniqueness, and `jv` validation diagnostics.
- **[`EvaluationReport` Reference](evaluation-report.md)** — Envelope, `spec.requirementSet`, `spec.run.attributes`, `spec.evaluator` provenance, the `pass`/`fail`/`not-assertable` outcome vocabulary, `reason` codes, `paths[]`, and roll-up invariants.
- **[Units and Names Reference](units-and-names.md)** — The 17-value closed `unit` enumeration, canonical `loadtest.*` and OpenTelemetry metrics, selection attributes, and dated group-metric support notes.

## Target capability specifications

Each target has one canonical description specifying what constructs it can assert natively, where post-run evaluation applies, and how units and timings convert:

- **[Gatling Target Reference](gatling.md)** — Gatling `<= 3.16` assertion DSL reachability across selection, metrics, aggregations, operators, units, and identity, plus a `3.17.0` SLO API note.
- **[JMeter Target Reference](jmeter.md)** — Non-assertion-first status of Apache JMeter `rel/v5.6.3`, post-run evaluation paths (JTL and `abstracta/jmeter-java-dsl` `v2.3` `TestPlanStats`), and `Transaction Controller` group timing boundaries.

A full target capability table for Grafana k6 is not yet published here; see [Units and Names Reference](units-and-names.md#group-metric-support-across-surveyed-tools) for dated k6 `v2.4.0` `group_duration` details.
