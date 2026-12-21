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

## `selector`

A map of attribute name to expected value, where every entry must match by equality. On a requirement, `selector` binds both `criteria` and `guards`.

| Aspect | Specification |
|---|---|
| Keys | Any string. Attribute names are not enumerated by the schema; `loadtest.group.name` is the only attribute key named by the schema, solely to constrain its value shape |
| Values | `string`, `number`, or `boolean` (`null` and arrays are rejected), except `loadtest.group.name`, which must be a non-empty array of strings (`minItems: 1`) |
| `{}` | Selects all recorded requests as a single pooled set |
| `loadtest.group.name` | Ordered array of literal recorded group names, outermost first, at any depth. Matched by equality as the complete hierarchy, never as a prefix. Each element is one literal name except `"*"`, which matches a group at that position with any name |
| Group-only selection | `loadtest.group.name` without `loadtest.request.name` selects traversals of that exact group hierarchy for group-level metrics (`loadtest.group.duration`, `loadtest.group.cumulated_duration`) and group counts/rates where supported by a target |
| `"*"` | Presence (attribute exists with any value), not a glob. `{http.route: "/api/*"}` matches the literal string `/api/*` |

### Quantification and the absent-hierarchy rule

1. **Position quantification on a requirement's `selector`:** `"*"` quantifies over each **request position** admitted by the selector — where a position is `(enclosing groups in order, request name)` as recorded by the run. A request name recorded under two hierarchies is two positions and two statements; a position observed many times is one statement. `{loadtest.request.name: "*"}` states the requirement once per recorded position at any depth. Inside `bad` or `good`, `"*"` does not quantify; it only narrows a fraction numerator.
2. **Absent-hierarchy rule:** Where a selector names a concrete request (`loadtest.request.name` is a value other than `"*"`), an absent `loadtest.group.name` means the empty hierarchy (no enclosing group). `{loadtest.request.name: "POST /checkout"}` and `{loadtest.group.name: ["Checkout"], loadtest.request.name: "POST /checkout"}` select disjoint request positions. When `loadtest.request.name` is absent or `"*"`, this rule does not fire, so `{}` and `{loadtest.request.name: "*"}` reach requests at any depth.
3. **Unnameable `*` literals:** Because `"*"` always means presence, a request or group whose literal recorded name is `*` cannot be named by a singular selector (though `{loadtest.request.name: "*"}` still enumerates it).
4. **Absence:** Except for the absent-hierarchy rule, a selector cannot express attribute absence.

Example selectors:

```yaml
selector: {}                                   # every request, pooled
selector: {loadtest.request.name: GET /}       # ungrouped request named "GET /"
selector:                                      # request inside one group
  loadtest.group.name: [MyGroup]
  loadtest.request.name: MyRequest
selector:                                      # request inside nested groups
  loadtest.group.name: [Checkout, Payment]
  loadtest.request.name: GET /test/id
selector:                                      # traversals of group hierarchy [Checkout]
  loadtest.group.name: [Checkout]
selector: {loadtest.request.name: "*"}         # quantified: one statement per recorded position
selector: {http.route: /api/v1/checkout}       # one endpoint, by OTel route attribute
```

## `predicate`

Used in both `requirement.criteria[]` and `requirement.guards[]`.

| Key | Required | Type | Constraint |
|---|---|---|---|
| `aggregation` | **yes** | string | `avg`, `min`, `max`, `count`, `rate`, `sum`, `stddev`, or a percentile matching `^p\d{1,2}(\.\d+)?$` |
| `op` | **yes** | string | `lt`, `lte`, `gt`, `gte`, `eq`, `neq` |
| `threshold` | **yes** | number | Numeric JSON/YAML number (strings such as `"500ms"` are rejected) |
| `unit` | **yes** | string | One of the 17 closed values in [Units and Names](units-and-names.md#units) |
| `metric` | conditional | string | Non-empty (`minLength: 1`); not enumerated by the schema |
| `bad` | no | [`selector`](#selector) | Narrows the requirement's selection to form the numerator of a fraction |
| `good` | no | [`selector`](#selector) | Narrows the requirement's selection to form the numerator of a fraction |
| `name` | no | string | Same rule as `metadata.name` |
| `displayName` | no | string | 1–200 characters, any script |

### Predicate composition rules

The schema enforces four constraints across predicate keys:

1. **`metric` is mutually exclusive with `bad` and `good`.**
2. **`bad` and `good` are mutually exclusive.**
3. **Fractions disallow percentiles and spread:** when `bad` or `good` is present, `aggregation` must be `rate` or `count`.
4. **Percentiles and spread require `metric`:** when `aggregation` is `avg`, `min`, `max`, `stddev`, `sum`, or matches `^p\d{1,2}(\.\d+)?$`, `metric` is required.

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

A predicate's identity is `name` if set, otherwise `aggregation`. Within a single requirement, predicate identities must be unique **within `criteria`** and **within `guards`** independently. A guard and a criterion in the same requirement may share an identity (for example, both having an unnamed `rate` predicate). JSON Schema cannot express this fallback uniqueness rule; `bash scripts/verify.sh` enforces it.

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

### What the JSON Schema does not check

- Whether `unit` matches the semantics of `aggregation` or `metric` (for example, `p95` of a duration in `{vu}` validates against the schema).
- Whether a `metric` or `selector` attribute name exists in OpenTelemetry or in any target.
- Whether a numeric `threshold` is domain-sensible (for example, negative values validate).
- Uniqueness of predicate identities (`name // aggregation`) within `criteria` or `guards` (enforced by `bash scripts/verify.sh`).
- Runtime execution or target reachability.
