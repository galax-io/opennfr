# `EvaluationReport` Reference

`EvaluationReport` is the OpenNFR document format for post-run evaluation results produced by evaluating decoded load-test measurements against a `RequirementSet`. Its canonical specification is the JSON Schema Draft 2020-12 file [`schema/opennfr.io/v1/evaluationreport.schema.json`](../../schema/opennfr.io/v1/evaluationreport.schema.json) (`$id`: `https://opennfr.io/schema/v1/evaluationreport.schema.json`). A full worked example is [`examples/nightly-soak-report.yaml`](../../examples/nightly-soak-report.yaml).

For recording steps, see [How to record post-run load-test results](../how-to/record-evaluation-results.md). For rationale behind the three-outcome model, see [About OpenNFR's design decisions](../explanation/design-decisions.md#guards-vs-criteria-and-the-three-outcome-model).

## Envelope

| Field | Required | Type / Value | Constraint |
|---|---|---|---|
| `apiVersion` | **yes** | string | Exact constant `opennfr.io/v1` |
| `kind` | **yes** | string | Exact constant `EvaluationReport` |
| `metadata` | **yes** | object | Same structure as [`RequirementSet` `metadata`](requirement-set.md#metadata) (`name`, optional `displayName`, optional `annotations`) |
| `spec` | **yes** | object | See [`spec`](#spec) |

`additionalProperties` is `false` at the root and on every object in the schema except `metadata.annotations` and `spec.run.attributes`.

## `spec`

| Field | Required | Type | Constraint |
|---|---|---|---|
| `requirementSet` | **yes** | object | See [`spec.requirementSet`](#specrequirementset) |
| `run` | no | object | See [`spec.run`](#specrun) |
| `evaluator` | **yes** | object | See [`spec.evaluator`](#specevaluator) |
| `outcome` | **yes** | string | Aggregate outcome (`pass`, `fail`, `not-assertable`) across `spec.requirements` |
| `requirements` | **yes** | array of [`requirementResult`](#requirementresult) | `minItems: 1`; unique `name` per entry |

## `spec.requirementSet`

| Field | Required | Type | Constraint |
|---|---|---|---|
| `name` | **yes** | string | Matches `^[a-z0-9]([a-z0-9-]*[a-z0-9])?$`; max 253 characters |

When `bash scripts/verify.sh` finds a `RequirementSet` in `examples/` whose `metadata.name` matches `spec.requirementSet.name`, it verifies that the sorted `spec.requirements[].name` list in the report matches the source `RequirementSet`.

## `spec.run`

| Field | Required | Type | Constraint |
|---|---|---|---|
| `attributes` | **yes** (when `run` is present) | object | `minProperties: 1`; values must be `string`, `number`, or `boolean` |

`spec.run.attributes` is an open map of OpenTelemetry semantic convention attributes identifying the evaluated run. Recommended attributes (checked against `opentelemetry.io` on `2026-12-21`):

| Attribute | OTel semconv status | Meaning |
|---|---|---|
| `service.name` | Stable | Logical name of the service under test |
| `deployment.environment.name` | Stable | Deployment environment (for example `staging`, `production`) |
| `cicd.pipeline.run.id` | Release Candidate | Unique identifier of the CI/CD pipeline run |
| `test.suite.name` | Development | Human-readable name of the test suite |

## `spec.evaluator`

Declares provenance of the evaluator that computed the statistics in the report.

| Field | Required | Type | Constraint |
|---|---|---|---|
| `name` | **yes** | string | `minLength: 1`; implementation or library name |
| `version` | **yes** | string | `minLength: 1`; evaluator version |
| `percentileMethod` | no | string | Closed enum: `exact`, `hdrhistogram`, `t-digest`, `fixed-buckets`, `unknown` |
| `relativeError` | no | number | Optional upper bound on relative estimation error in `[0, 1]` (`0` for exact calculations) |

## Outcomes, reasons, and roll-up

### `outcome`

Every result level (`paths[]`, `predicateResult`, `requirementResult`, and `spec.outcome`) uses the closed three-state vocabulary:

| Value | Meaning |
|---|---|
| `pass` | Evaluated condition held and its applicability guards held |
| `fail` | Threshold was violated (`threshold-not-met`) |
| `not-assertable` | Condition could not be asserted against the system |

### `reason`

Closed enumeration explaining a `fail` or `not-assertable` outcome:

| `reason` | Allowed `outcome` | Meaning |
|---|---|---|
| `threshold-not-met` | `fail` | Measured value violated `op` + `threshold` |
| `guard-violated` | `not-assertable` | A `guard` of the requirement failed, so criteria cannot judge the system |
| `path-not-found` | `not-assertable` | Selected request or group position did not appear in the run |
| `no-data` | `not-assertable` | No samples (or zero denominator) were available to compute the statistic |
| `unsupported-construct` | `not-assertable` | Evaluator or target does not support the predicate construct |

### Outcome and `reason` constraints by level

| Level | `pass` | `fail` | `not-assertable` |
|---|---|---|---|
| `pathResult` | `actualValue` **required**; `reason` **forbidden** | `actualValue` **required**; `reason: threshold-not-met` **required** | `actualValue` optional; `reason` **required** (`guard-violated`, `path-not-found`, `no-data`, or `unsupported-construct`) |
| `predicateResult` | `actualValue` XOR `paths` **required**; `reason` **forbidden** | `actualValue` XOR `paths` **required**; `reason: threshold-not-met` **required** | `actualValue` and `paths` optional (mutually exclusive if present); `reason` **required** (any `notAssertableReason`) |
| `requirementResult` | `reason` **forbidden** | `reason` optional (if present, must be `threshold-not-met`) | `reason` optional in schema (if present, must be a `notAssertableReason`); **required** as `guard-violated` when any guard is `fail` |

### Roll-up and guard semantic rules

The schema validates field shapes and local `outcome`/`reason` combinations; `bash scripts/verify.sh` enforces cross-field semantic roll-up across the document:

1. **Roll-up precedence:** `fail > not-assertable > pass`.
2. **Quantified `paths[]` roll-up:** when `paths[]` is present on a `predicateResult`, `predicateResult.outcome` must equal the roll-up of `[paths[].outcome]`.
3. **Violated guard rule:** when any guard in `requirementResult.guards[]` has `outcome: fail` (with `reason: threshold-not-met`), every criterion in `requirementResult.criteria[]` (and every entry in its `paths[]`) and the `requirementResult` itself must carry `outcome: not-assertable` with `reason: guard-violated`.
4. **Not-assertable guard rule:** when any guard is `not-assertable` and no guard failed, no criterion or `paths[]` entry may carry `outcome: pass`. The `requirementResult.outcome` rolls up to `fail` if any criterion is `fail`, otherwise `not-assertable`.
5. **Passing or absent guards:** when all guards are `pass` (or `guards` is omitted), `requirementResult.outcome` equals the roll-up of `[criteria[].outcome]`.
6. **Document roll-up:** `spec.outcome` equals the roll-up of `[spec.requirements[].outcome]`.
7. **Run guards:** every [run guard](requirement-set.md#run-guards) of the source `RequirementSet` is listed in the `guards` of each requirement, with the same result everywhere. A violated one therefore takes every requirement down by rule 3. `bash scripts/verify.sh` checks this where the source set is in `examples/`.

## `requirementResult`

| Field | Required | Type | Constraint |
|---|---|---|---|
| `name` | **yes** | string | Requirement identifier from the source `RequirementSet`; unique within `spec.requirements` |
| `displayName` | no | string | 1–200 characters, inert |
| `outcome` | **yes** | [`outcome`](#outcome) | Rolled-up requirement outcome |
| `reason` | no | [`reason`](#reason) | Forbidden on `pass`; required as `guard-violated` when a guard failed |
| `guards` | no | array of [`predicateResult`](#predicateresult) | `minItems: 1` if present; unique `predicateId` within `guards` |
| `criteria` | **yes** | array of [`predicateResult`](#predicateresult) | `minItems: 1`; unique `predicateId` within `criteria` |

## `predicateResult`

| Field | Required | Type | Constraint |
|---|---|---|---|
| `predicateId` | **yes** | string | `name` or `aggregation` matching the source predicate (`name` or `aggregation` pattern) |
| `displayName` | no | string | 1–200 characters, inert |
| `op` | **yes** | string | `lt`, `lte`, `gt`, `gte`, `eq`, `neq` |
| `threshold` | **yes** | number | Numeric threshold from the source predicate |
| `unit` | **yes** | string | One of the 17 closed values in [Units and Names](units-and-names.md#units) |
| `actualValue` | conditional | number | Measured scalar value in `unit`; mutually exclusive with `paths` |
| `paths` | conditional | array of [`pathResult`](#pathresult) | `minItems: 1`; per-position results for quantified selectors; mutually exclusive with `actualValue` |
| `outcome` | **yes** | [`outcome`](#outcome) | Predicate outcome |
| `reason` | conditional | [`reason`](#reason) | Forbidden on `pass`; required on `fail` and `not-assertable` |

## `pathResult`

| Field | Required | Type | Constraint |
|---|---|---|---|
| `path` | **yes** | array of string | `minItems: 1`; each item `minLength: 1`; enclosing group names outermost first, followed by the request name when present |
| `actualValue` | conditional | number | Measured value in the predicate's `unit`; required on `pass` and `fail` |
| `outcome` | **yes** | [`outcome`](#outcome) | Path outcome |
| `reason` | conditional | [`reason`](#reason) | Forbidden on `pass`; required on `fail` and `not-assertable` |

Example `paths[]` breakdown:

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
