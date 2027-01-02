# `RequirementSet` Reference

`RequirementSet` is the OpenNFR document format for tool-agnostic load testing requirements. Its canonical specification is the JSON Schema Draft 2020-12 file [`schema/opennfr.io/v1/requirementset.schema.json`](../../schema/opennfr.io/v1/requirementset.schema.json) (`$id`: `https://opennfr.io/schema/v1/requirementset.schema.json`).

For authoring steps, see [How to express latency, error-rate, and load-guard requirements](../how-to/express-requirements.md). For design rationale, see [About OpenNFR's design decisions](../explanation/design-decisions.md).

## Envelope

| Field | Required | Type / Value | Constraint |
|---|---|---|---|
| `apiVersion` | **yes** | string | Exact constant `opennfr.io/v1` |
| `kind` | **yes** | string | Exact constant `RequirementSet` |
| `metadata` | **yes** | object | See [`metadata`](#metadata) |
| `spec` | **yes** | object | See [`spec`](#spec) |

`additionalProperties` is `false` at the root and on every object in the schema except [`selector`](#selector) and [`metadata.annotations`](#metadata). Any unknown field fails schema validation.

## `metadata`

| Field | Required | Type | Constraint |
|---|---|---|---|
| `name` | **yes** | string | Matches `^[a-z0-9]([a-z0-9-]*[a-z0-9])?$`; max 253 characters |
| `displayName` | no | string | 1–200 characters, any script; inert (see [`displayName`](#displayname)) |
| `annotations` | no | map of string to string | Free-form metadata; the `opennfr.io/` key prefix is reserved |

`metadata.annotations` is the only extension point in the format. Nothing in the format reads it.

## `spec`

| Field | Required | Type | Constraint |
|---|---|---|---|
| `requirements` | **yes** | array of [`requirement`](#requirement) | `minItems: 1` |
| `guards` | no | array of [`predicate`](#predicate) | `minItems: 1` if present; see [run guards](#run-guards) |

### Run guards

`spec.guards` holds conditions of the whole run that every requirement assumes, such as the load the run had to reach:

```yaml
spec:
  guards:
    - name: reached-target-rate
      aggregation: rate
      op: gte
      threshold: 1000
      unit: "{request}/s"
  requirements:
    - name: checkout
      selector: {loadtest.request.name: POST /checkout}
      criteria:
        - {metric: loadtest.request.duration, aggregation: p99, op: lte, threshold: 500, unit: ms}
```

- A run guard is stated once, over all requests of the run, whatever a requirement selects. It is neither narrowed nor quantified, and its units are those of a predicate over requests.
- It is a guard of every requirement: when it is violated, no requirement is assertable. In an [`EvaluationReport`](evaluation-report.md) it is listed among the `guards` of each requirement, with one and the same result.
- A condition that only some requirements assume goes under those requirements, or those requirements go into another document.
- A reader written for an earlier release may ignore the key without an error. Check that it reads run guards before relying on one ([Gatling](gatling.md#preconditions-and-binding-behavior)).

## `requirement`

| Field | Required | Type | Constraint |
|---|---|---|---|
| `name` | **yes** | string | Same rule as `metadata.name` (`^[a-z0-9]([a-z0-9-]*[a-z0-9])?$`, max 253 characters) |
| `selector` | **yes** | object | See [`selector`](#selector); `{}` selects all requests |
| `criteria` | **yes** | array of [`predicate`](#predicate) | `minItems: 1` |
| `guards` | no | array of [`predicate`](#predicate) | `minItems: 1` if present |
| `displayName` | no | string | 1–200 characters, any script |

### `criteria` vs `guards`

`criteria` and `guards` hold identical [`predicate`](#predicate) objects. They differ in semantics:

- A violated **criterion** indicates that the system under test did not meet the requirement.
- A violated **guard** indicates that the test run did not happen in the intended load regime, so criteria under that requirement cannot establish that the system passed.

A guard under a requirement binds that requirement's `selector`. A condition of the whole run is a [run guard](#run-guards).

## `selector`

A map of attribute name to expected value, saying which requests a statement is about. On a requirement, `selector` binds both `criteria` and `guards`. This section is the whole rule: the schema and the [glossary](../../GLOSSARY.md#selector) give the meaning of the term and link here.

| Aspect | Specification |
|---|---|
| Keys | Any string. Attribute names are not enumerated by the schema; it names only `loadtest.group.name` and `loadtest.request.name`, for the value shape of the first and the rules below |
| Values | `string`, `number`, or `boolean` (`null` and arrays are rejected), except `loadtest.group.name`, which must be a non-empty array of strings (`minItems: 1`) |

### Selection rules

1. **Every entry matches by equality.** A request is selected when it carries every key of the selector with that value. `{}` is every request, pooled into one set.
2. **Requests or group traversals.** A selector that gives `loadtest.group.name` and no `loadtest.request.name` selects traversals of that group hierarchy, for `loadtest.group.duration`, `loadtest.group.cumulated_duration` and their counts and rates, where a target supports them. Every other selector selects requests.
3. **A hierarchy is whole.** `loadtest.group.name` is the ordered list of the enclosing groups, outermost first, at any depth. Each element is one literal group name, and the list matches the whole hierarchy, never a prefix of it. A group recorded as `Checkout / Payment` is one element and not two.
4. **A request named without a group is at the root.** Where a selector names a request (`loadtest.request.name` with a value other than `"*"`), an absent `loadtest.group.name` means the empty hierarchy: the request has no enclosing group. So `{loadtest.request.name: POST /checkout}` and the request of that name inside `Checkout` are different requests. The rule does not fire where no request is named, so `{}`, `{http.route: /health}` and `{loadtest.request.name: "*"}` reach requests at any depth. This is the only way a selector can require that something is absent.
5. **`"*"` is presence.** It matches any value of an attribute that is present, and it is not a glob: `{http.route: "/api/*"}` matches the literal string `/api/*`. As an element of `loadtest.group.name` it is a group at that position with any name, so `["*"]` is exactly one level, and nothing spells "inside a group at any depth". A request or group whose recorded name is `*` therefore cannot be named.
6. **On a requirement's selector, `"*"` also quantifies.** The requirement is stated once of each position the selector admits: for requests, the enclosing groups in order and then the name; for traversals, the group hierarchy. One name under two hierarchies is two statements, and one position hit a thousand times is one. Where no position is admitted there is no statement at all, which passes vacuously. Without `"*"` there is one statement over everything selected, even when that is nothing.
7. **`bad` and `good` narrow and do not quantify.** The numerator is the selected requests that also match. It names neither a request nor a group: the schema rejects `loadtest.request.name` and `loadtest.group.name` there, because which requests is the job of the requirement's selector. A numerator that disagrees with the selector on another attribute is empty by construction, and the schema cannot see that. The only numerator a surveyed target renders is `{error.type: "*"}`.

### Worked examples

The first table is what a run recorded. The second says what each selector picks from it, and `scripts/verify.sh` evaluates every row by the rules above and fails on a row that disagrees. `picks` is the requirement's selection, or the numerator where one is given, and `rejected` means the schema refuses the document. `statements` is how many times the requirement is stated.

<!-- selector-run -->

| id | record | attributes |
|---|---|---|
| `r1` | request | `{loadtest.request.name: POST /checkout}` |
| `r2` | request | `{loadtest.group.name: [Checkout], loadtest.request.name: POST /checkout, error.type: "500"}` |
| `r3` | request | `{loadtest.group.name: [Checkout], loadtest.request.name: POST /checkout}` |
| `r4` | request | `{loadtest.group.name: [Checkout, Payment], loadtest.request.name: GET /test/id}` |
| `r5` | request | `{loadtest.request.name: GET /health, http.route: /health, error.type: timeout}` |
| `r6` | request | `{loadtest.group.name: [Search], loadtest.request.name: GET /health, http.route: /health}` |
| `t1` | traversal | `{loadtest.group.name: [Checkout]}` |
| `t2` | traversal | `{loadtest.group.name: [Checkout, Payment]}` |
| `t3` | traversal | `{loadtest.group.name: [Search], error.type: "500"}` |

<!-- selector-examples -->

| `selector` | numerator | picks | statements |
|---|---|---|---|
| `{}` | | `r1 r2 r3 r4 r5 r6` | 1 |
| `{loadtest.request.name: POST /checkout}` | | `r1` | 1 |
| `{loadtest.group.name: [Checkout], loadtest.request.name: POST /checkout}` | | `r2 r3` | 1 |
| `{loadtest.request.name: GET /test/id}` | | `none` | 1 |
| `{loadtest.group.name: [Checkout, Payment], loadtest.request.name: GET /test/id}` | | `r4` | 1 |
| `{loadtest.group.name: [Search, Payment], loadtest.request.name: GET /test/id}` | | `none` | 1 |
| `{loadtest.group.name: [Payment, Checkout], loadtest.request.name: GET /test/id}` | | `none` | 1 |
| `{loadtest.group.name: [Checkout, Shipping], loadtest.request.name: GET /test/id}` | | `none` | 1 |
| `{loadtest.request.name: "*"}` | | `r1 r2 r3 r4 r5 r6` | 5 |
| `{loadtest.group.name: [Checkout], loadtest.request.name: "*"}` | | `r2 r3` | 1 |
| `{loadtest.group.name: ["*"], loadtest.request.name: "*"}` | | `r2 r3 r6` | 2 |
| `{http.route: /health}` | | `r5 r6` | 1 |
| `{http.route: "/*"}` | | `none` | 1 |
| `{error.type: "*"}` | | `r2 r5` | 2 |
| `{loadtest.request.name: "*", error.type: "404"}` | | `none` | 0 |
| `{loadtest.group.name: [Checkout]}` | | `t1` | 1 |
| `{loadtest.group.name: ["*"]}` | | `t1 t3` | 2 |
| `{loadtest.group.name: [Checkout, "*"]}` | | `t2` | 1 |
| `{}` | `bad: {error.type: "*"}` | `r2 r5` | 1 |
| `{loadtest.request.name: "*"}` | `bad: {error.type: "*"}` | `r2 r5` | 5 |
| `{}` | `good: {http.route: /health}` | `r5 r6` | 1 |
| `{loadtest.group.name: [Checkout], loadtest.request.name: POST /checkout}` | `bad: {error.type: "*"}` | `r2` | 1 |
| `{http.route: /health}` | `bad: {http.route: /checkout}` | `none` | 1 |
| `{loadtest.group.name: [Checkout], loadtest.request.name: "*"}` | `bad: {loadtest.request.name: POST /checkout}` | `rejected` | |
| `{}` | `bad: {loadtest.group.name: [Checkout]}` | `rejected` | |

## `predicate`

Used in `requirement.criteria[]`, `requirement.guards[]` and `spec.guards[]`.

| Key | Required | Type | Constraint |
|---|---|---|---|
| `aggregation` | **yes** | string | `avg`, `min`, `max`, `count`, `rate`, `sum`, `stddev`, or a percentile matching `^p\d{1,2}(\.\d+)?$` |
| `op` | **yes** | string | `lt`, `lte`, `gt`, `gte`, `eq`, `neq` |
| `threshold` | **yes** | number | Numeric JSON/YAML number (strings such as `"500ms"` are rejected) |
| `unit` | **yes** | string | One of the 17 closed values in [Units and Names](units-and-names.md#units) |
| `metric` | conditional | string | Non-empty (`minLength: 1`); not enumerated by the schema |
| `bad` | no | [`selector`](#selector) | Narrows the requirement's selection to form the numerator of a fraction; names no request and no group |
| `good` | no | [`selector`](#selector) | The same, for the side that went right |
| `name` | no | string | Same rule as `metadata.name` |
| `displayName` | no | string | 1–200 characters, any script |

### Predicate composition rules

The schema enforces these constraints across predicate keys:

1. **`metric` is mutually exclusive with `bad` and `good`.**
2. **`bad` and `good` are mutually exclusive.**
3. **Fractions disallow percentiles and spread:** when `bad` or `good` is present, `aggregation` must be `rate` or `count`.
4. **Percentiles and spread require `metric`:** when `aggregation` is `avg`, `min`, `max`, `stddev`, `sum`, or matches `^p\d{1,2}(\.\d+)?$`, `metric` is required.
5. **A numerator names no request and no group:** `loadtest.request.name` and `loadtest.group.name` are rejected inside `bad` and `good`.
6. **Without a `metric`, the shape fixes the `unit`:**

| Predicate | Requirement selects requests | Requirement selects group traversals |
|---|---|---|
| `rate` over a fraction | `%` or `1` | `%` or `1` |
| `count` | `{request}` | `{iteration}` |
| `count` over a fraction | `{request}` | `{iteration}`, or `{request}` |
| `rate` without `bad` or `good` | `{request}/s` | `{iteration}/s` |

One iteration is one traversal of the selected group. A count of a fraction of traversals is also accepted in `{request}`, the spelling `gatling-picatinny` 1.31.0 reads (checked `2026-12-30`). The rules apply to `criteria` and `guards` alike.

`count` and `rate` are exempt from rule 4, permitting three predicate shapes:

| Optional key present | Subject reduced | Valid aggregations |
|---|---|---|
| `metric` | Observations of the named metric on selected items | `p50`…`p99.9` (`^p\d{1,2}(\.\d+)?$`), `avg`, `min`, `max`, `stddev`, `sum`, `count`, `rate` |
| `bad` or `good` | Fraction of selected items matching the sub-selector over the requirement's selection | `rate` (share), `count` (numerator count) |
| neither | The selected requests or group traversals themselves | `count` (total), `rate` (per second) |

### `aggregation` details

- **Percentiles:** `^p\d{1,2}(\.\d+)?$` admits `p0.1`, `p50`, `p95`, `p99`, `p99.9`, and `p99.99`. `p999` and `p100` are rejected (use `p99.9` and `max`).
- **`rate` across the three predicate shapes:**
  - Over requests themselves (neither `metric` nor `bad`/`good`): requests per second (`count / window duration`).
  - Over a fraction (`bad` or `good`): ratio/share of the requirement's selection.
  - Over a `metric`: observations of that metric per second (equals request rate only when every selected request records one observation).

### Predicate identity (`predicateId`)

A predicate's identity is `name` if set, otherwise `aggregation`. Within a single requirement, predicate identities must be unique **within `criteria`** and **within `guards`** independently. A guard and a criterion in the same requirement may share an identity (for example, both having an unnamed `rate` predicate). Run guards must be unique within `spec.guards`, and no guard of a requirement may take the identity of a run guard, because a report lists both in one list. JSON Schema cannot express this fallback uniqueness rule; `bash scripts/verify.sh` enforces it.

## `displayName`

`displayName` (1–200 characters, any script) is permitted on `metadata`, `requirement`, and `predicate` — not on `spec`. It is strictly inert: nothing selected, measured, compared, or rolled up depends on it.

## Validation behavior

### Schema validation messages (`jv`)

| Invalid input | `jv` error message |
|---|---|
| Misspelled key `agregation:` | `missing property 'aggregation'` (and `additional properties 'agregation' not allowed`) |
| `p95` without `metric` | `missing property 'metric'` |
| `p95` with `bad` | `value must be one of 'rate', 'count'` |
| `metric` and `bad` together | `not failed` |
| `unit: mss` | `value must be one of 'ns', 'us', 'ms', ...` |
| `op: "<="` | `value must be one of 'lt', 'lte', 'gt', 'gte', 'eq', 'neq'` |
| `threshold: "500ms"` | `got string, want number` |
| `name: Checkout` | `does not match pattern` |
| Requirement without `selector` | `missing property 'selector'` |
| `criteria: []` | `minItems: got 0, want 1` |
| A count of requests in `%` | `value must be '{request}'` |
| A share in `ms` | `value must be one of '%', '1'` |
| `bad` naming a request | `false schema` at `.../bad/loadtest.request.name` |

### What the JSON Schema does not check

- Whether `unit` matches the `metric` (for example, `p95` of a duration in `{vu}` validates against the schema).
- A numerator that disagrees with the requirement's selector on an attribute, which is empty by construction.
- Whether a `metric` or `selector` attribute name exists in OpenTelemetry or in any target.
- Whether a numeric `threshold` is domain-sensible (for example, negative values validate).
- Uniqueness of predicate identities (`name // aggregation`) within `criteria` or `guards`, and between `guards` and `spec.guards` (enforced by `bash scripts/verify.sh` and the [Go SDK](../../sdk/go/README.md)).
- Runtime execution or target reachability.
