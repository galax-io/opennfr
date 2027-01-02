# How to record post-run load-test results

Produce an `EvaluationReport` YAML document when an external evaluator computes statistics from decoded run measurements (for example, a JMeter JTL file, `jmeter-java-dsl` `TestPlanStats`, or Gatling `simulation.log`) against a `RequirementSet`.

> OpenNFR defines the format of `EvaluationReport` and its rules. Nothing in this repository computes the numbers: your evaluator does.

## Identify the source `RequirementSet`, run, and evaluator

1. Set the envelope (`apiVersion: opennfr.io/v1`, `kind: EvaluationReport`, `metadata.name`).
2. Reference the evaluated `RequirementSet` in `spec.requirementSet.name` using its exact `metadata.name`.
3. If you include `spec.run.attributes`, populate it with primitive OpenTelemetry attributes (`string`, `number`, `boolean`) such as `service.name`, `deployment.environment.name`, `cicd.pipeline.run.id`, and `test.suite.name`.
4. Declare `spec.evaluator` with `name`, `version`, and—when percentiles are computed—`percentileMethod` and `relativeError`:

   ```yaml
   spec:
     requirementSet:
       name: checkout-release-soak
     run:
       attributes:
         service.name: checkout
         deployment.environment.name: staging
         cicd.pipeline.run.id: "run-98412"
         test.suite.name: checkout-release-soak
     evaluator:
       name: example-evaluator
       version: "1.0.0"
       percentileMethod: hdrhistogram
       relativeError: 0.001
   ```

   If your evaluator uses a heuristic whose error bound is unknown (such as `EmbeddedStatsSummary` in `jmeter-java-dsl`), set `percentileMethod: unknown` and omit `relativeError`.

## Map each predicate result

Copy `op`, `threshold`, and `unit` from the source predicate, and set `predicateId` to the source predicate's `name` if present, or its `aggregation` otherwise.

- **For a non-quantified selector:** record `actualValue` in the predicate's `unit`:
  - If the threshold held (and guards held), set `outcome: pass` and omit `reason`.
  - If the threshold was violated, set `outcome: fail` and `reason: threshold-not-met`.
- **For a quantified selector (`"*"`):** omit scalar `actualValue` and populate `paths[]` with one entry per recorded position (`path` array outermost group first, then request name):

  ```yaml
  - predicateId: p95
    op: lte
    threshold: 500
    unit: ms
    outcome: fail
    reason: threshold-not-met
    paths:
      - path: ["Checkout", "POST /checkout"]
        actualValue: 640
        outcome: fail
        reason: threshold-not-met
      - path: ["GET /health"]
        actualValue: 45
        outcome: pass
  ```

- **When a criterion cannot be evaluated:** set `outcome: not-assertable` and choose the matching `reason`:
  - `path-not-found` — the selected request or group position did not appear in the run.
  - `no-data` — zero samples or a zero denominator prevented computing the statistic.
  - `unsupported-construct` — your evaluator or data source cannot compute that construct (for example, `sum` or `loadtest.group.name` in `TestPlanStats`).

## Apply guard propagation and roll up outcomes

List every run guard of the source set (`spec.guards`) in the `guards` of each requirement, with the same result everywhere, then apply these steps:

1. **If any guard in a requirement has `outcome: fail`:** mark every criterion (and every `paths[]` entry) and the requirement itself with `outcome: not-assertable` and `reason: guard-violated`. Do not report `pass` even if `actualValue` looks healthy.
2. **If a guard is `not-assertable` (and none failed):** do not mark any criterion or `paths[]` entry as `pass`; roll the requirement up to `fail` if any criterion failed, otherwise `not-assertable`.
3. **Otherwise:** roll up `paths[]` -> `predicateResult.outcome` -> `requirementResult.outcome` -> `spec.outcome` using precedence `fail > not-assertable > pass`.

See [the `EvaluationReport` reference](../reference/evaluation-report.md) for exact field constraints, [`examples/nightly-soak-report.yaml`](../../examples/nightly-soak-report.yaml) for a complete valid report, and [How to validate OpenNFR documents](validate-documents.md) to verify your output. In Go, [check the report against its set](read-and-write-in-go.md#check-a-report-against-its-set).
