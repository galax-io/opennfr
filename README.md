# OpenNFR

**One format for load testing requirements, written once and naming no tool.**

A performance requirement — *"checkout answers within 500 ms and fewer than 5 % of its requests
fail"* — outlives every tool that ever checks it. Today it is rewritten from scratch for each one,
in that tool's grammar, with that tool's metric names and that tool's idea of failure. OpenNFR is
an attempt to write it down once, in a form a schema can check and a person can read.

## What exists

| | |
|---|---|
| **The schemas** | [`schema/opennfr.io/v1/requirementset.schema.json`](schema/opennfr.io/v1/requirementset.schema.json) and [`schema/opennfr.io/v1/evaluationreport.schema.json`](schema/opennfr.io/v1/evaluationreport.schema.json) — [JSON Schema Draft 2020-12](https://json-schema.org/draft/2020-12/schema). They decide; this page explains |
| **A validated corpus** | [`examples/`](examples/) — checked against the schemas on every commit, so this page cannot drift away from what the schemas accept |
| **A gate** | `bash scripts/verify.sh` — both schemas (`jv`), embedded examples, YAML-to-JSON checks (`yq` + `jq`), semantic checks, the README tables, the links and the language |

**What does not exist**: nothing renders or evaluates a document in this repository yet. There is no
renderer that turns a requirement into a load generator's own assertions, and no SDK implementation
in any language here. You can write a requirement or an evaluation report, validate it, review it
and keep it in version control. You cannot yet execute it from this repository.

`ideas/` holds ideas — constructs the format does not have. Nothing on this page links there.

---

## The problem

Every load testing tool can assert a threshold. No two agree on how to say so:

```javascript
// k6
thresholds: { 'http_req_duration{name:checkout}': ['p(95)<500'] }
```
```yaml
# Taurus
- "p95 of Checkout>500ms, stop as failed"
```
```yaml
# Keptn v1 (slo.yaml)
objectives: [{ sli: response_time_p95, pass: [{ criteria: ["<500"] }] }]
```

Three grammars, three metric vocabularies, three notions of failure — and none survives a move to
another tool.

The obvious existing answers were surveyed and none fits (each checked against primary
documentation on 2026-12-10):

- **OpenSLO** ([v1 SLO schema](https://openslo.com/schema/v1/slo/), checked 2026-12-10) describes a
  service in production over a rolling or calendar `timeWindow` with an error budget
  (`budgetingMethod`), not a single load-test run with a pass/fail gate. What OpenNFR borrows from
  OpenSLO is deliberate — the Kubernetes-style envelope, the `op` values (`lt`, `lte`, `gt`,
  `gte`), and the `good`/`bad` ratio framing — so that the two read alike on either side of a
  release.
- **Keptn** ([Keptn v1 `slo.yaml`](https://v1.keptn.sh/docs/1.0.x/reference/files/slo/) — EOL
  2023-12-22 — and [Keptn `AnalysisDefinition` CRD](https://keptn.sh/stable/docs/reference/crd-reference/analysisdefinition/),
  checked 2026-12-10) addresses CI quality gates with a vocabulary entirely its own, first via
  `slo.yaml` objectives and string criteria and later via Kubernetes CRDs.
- **k6 thresholds** ([k6 Thresholds docs](https://grafana.com/docs/k6/latest/using-k6/thresholds/),
  checked 2026-12-10) are embedded in k6 test scripts over k6's own metric names and tag filters,
  making them tool-internal by construction.
- **Taurus PassFail** ([Taurus Pass/Fail Criteria docs](https://gettaurus.org/docs/PassFail/),
  checked 2026-12-10) defines pass/fail rules in Taurus's own string grammar over Taurus KPI
  subjects, making them tool-internal by construction.
- **gatling-picatinny's `assertionFromYaml`**
  ([Assertions reference](https://github.com/galax-io/gatling-picatinny/blob/main/docs/reference/transactions-and-assertions.md#legacy-nfr-yaml-assertions-deprecated-since-1180),
  [Deprecations reference](https://github.com/galax-io/gatling-picatinny/blob/main/docs/reference/deprecations.md#assertions),
  [v1.18.0 release](https://github.com/galax-io/gatling-picatinny/releases/tag/v1.18.0), checked
  2026-12-10) was tool-internal to Gatling by construction and has been deprecated since v1.18.0
  (slated for removal no earlier than 2.0.0 as part of an assertions API redesign).
- **SLA4OAI** ([1.0.0-Draft specification](https://github.com/isa-group/SLA4OAI-Specification/blob/master/versions/1.0.0-Draft.md),
  checked 2026-12-10) extends OpenAPI (`x-sla`) to describe API service-level agreements — usage
  plans, quotas, and limitations — which are contracts, not load-test runs.

One fact is worth knowing before designing anything on OpenTelemetry, and it is negative. **No
load generator publishes semantic convention names.** OTLP output is common —
[k6](https://grafana.com/docs/k6/latest/results-output/real-time/opentelemetry/),
[Locust](https://docs.locust.io/en/stable/telemetry.html),
[Artillery](https://www.artillery.io/docs/observability), and
[Gatling Enterprise](https://docs.gatling.io/integrations/observability-tools/otel/) all have it —
but it is a transport, not a vocabulary: k6 emits `k6_http_req_duration` in milliseconds where
another tool names the same quantity something else in seconds. "The tool speaks OTel" does not
mean "the tool is compatible". *(Checked against each tool's documentation, 2026-12-10.)*

## A document

This is [`examples/one-request-is-fast.yaml`](examples/one-request-is-fast.yaml), whole — the
smallest thing the schema accepts:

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

Read it as one sentence: *of the requests the tool records as `POST /checkout`, the 95th percentile
of the duration must be at most 500 ms.*

No tool is named anywhere in it — not in a field, a value, or a metric name. That is the point, and
it is the one property the format will not trade away.

---

## How it works

```
RequirementSet          the document — an envelope and a list
└── requirement         one human sentence about one set of requests
    ├── selector        WHICH requests — written once, for everything below it
    ├── criteria[]      what must be true of them
    └── guards[]        what must have been true of the run for that to mean anything
```

Everything under `criteria` and `guards` is the same shape, a **predicate**:

```yaml
metric: loadtest.request.duration   # optional — what to measure, if anything
aggregation: p95                       # how to reduce many numbers to one
op: lte                                # how to compare it
threshold: 500                         # to what
unit: ms                               # in what
```

The last four keys are always there and are the entire grammar. There is no expression language and
no `"p95 < 500ms"` string to parse.

> **Why structure and not a string.** A grammar inside a specification has to be reimplemented,
> identically, in every backend that reads it — and it never is. `{aggregation: p95, op: lte,
> threshold: 500, unit: ms}` is more verbose than `"p95 < 500ms"` and needs no parser anybody can
> get subtly wrong. Both Keptn v1's criteria strings and Taurus's PassFail expressions require a
> custom string parser (see § *The problem*).

### A requirement says which requests once

Every criterion and every guard beneath it is about those requests.

```yaml
- name: checkout
  displayName: Checkout is fast and reliable
  selector:
    loadtest.request.name: POST /checkout      # said once
  criteria:
    - {metric: loadtest.request.duration, aggregation: p99, op: lte, threshold: 500, unit: ms}
    - {bad: {error.type: "*"},               aggregation: rate, op: lte, threshold: 5,   unit: "%"}
```

One requirement, because it is one human sentence.

> **Why the selection is not on the criterion.** It used to be, inside an `indicator` object. That
> forced a requirement about one endpoint being fast *and* reliable to become two requirements
> repeating the same selector — two objects for one sentence, and two places to edit when the
> request is renamed.

### What a criterion can be about

Every criterion is those four keys. What it *reduces* depends on which optional key it carries — and
it carries at most one:

| Carries | It is about | Aggregations that mean anything |
|---|---|---|
| `metric` | a quantity the selected requests carry — their duration, their body size | `p50`…`p99.9`, `avg`, `min`, `max`, `stddev`, `sum`, `count`, `rate` |
| `bad` or `good` | a fraction of the selected requests | `rate` — the share; `count` — how many |
| neither | the selected requests themselves | `count` — how many; `rate` — how many per second |

The schema enforces it. A percentile without a `metric` is rejected: there are no values to take a
percentile of. A percentile with `bad` is rejected: a percentile of a fraction is not a number
anyone wants. `metric` together with `bad` is rejected: one measures, the other counts.

### The same run, four ways

A run made **1000 requests** recorded as `POST /checkout`, **30** carrying `error.type`, with a
99th-percentile duration of 480 ms and a slowest of 1200 ms:

| Criterion | What is reduced | Actual | Must be | |
|---|---|---|---|---|
| `p99` of the metric | the **durations** of the 1000 requests | 480 ms | ≤ 500 ms | pass |
| `max` of the metric | the same durations | 1200 ms | ≤ 1000 ms | **fail** |
| `rate` with `bad` | 30 **÷** 1000 | 3 % | ≤ 5 % | pass |
| `count` with `bad` | how many matched `bad` | 30 | ≤ 20 | **fail** |

The top two reduce values a metric carries. The bottom two reduce counts of requests, and no metric
is involved — which is why there is no `error_rate` metric and never will be.

---

## Every field

### The envelope

```yaml
apiVersion: opennfr.io/v1     # required, this exact string
kind: RequirementSet          # required, this exact string
metadata: {...}               # required
spec: {...}                   # required
```

Borrowed from Kubernetes. `apiVersion` is how a v2 is told apart from a v1 by a consumer that has to
read both, and the shape is one every ops reader already recognises.

Unknown fields are rejected here and at every level below. Two maps are intentionally open, for
different reasons: `selector`, whose keys are attribute names that cannot be enumerated in advance,
and `metadata.annotations`, which holds free-form string metadata as the format's sole extension
point.

> **Why an unknown field is an error.** Under lenient parsing a misspelled `agregation:` silently
> disables a criterion and turns the run green. That is the same silent lie as reporting success on
> missing data, and it is forbidden for the same reason.

### `metadata`

| Field | | Constraint |
|---|---|---|
| `name` | **required** | matches `^[a-z0-9]([a-z0-9-]*[a-z0-9])?$`; max 253 characters |
| `displayName` | optional | 1–200 characters, any script |
| `annotations` | optional | map of string to string |

`annotations` is the **only extension point in the format**, and the `opennfr.io/` prefix is
reserved. Anything the format does not model goes there — a ticket link, an owning team, a
paragraph of prose. Nothing in the format reads it, which is the point: an escape hatch that cannot
quietly become a feature.

### `spec.requirements`

An array, `minItems: 1`. A document with no requirements states nothing, and a document that states
nothing should not validate.

### A requirement

| Field | | Constraint |
|---|---|---|
| `name` | **required** | as `metadata.name` |
| `selector` | **required** | object; `{}` is legal and means every request |
| `criteria` | **required** | array, `minItems: 1` |
| `guards` | optional | array, `minItems: 1` if present |
| `displayName` | optional | 1–200 characters |

`selector` is required rather than defaulted. Every requirement is about *some* set of requests or
group traversals, and the set of all requests is written `selector: {}` — visibly, as a decision,
rather than by leaving a line out.

### `selector` — which requests or group traversals

A map of attribute name to expected value. Every entry must match.

```yaml
selector: {}                                   # every request, said explicitly
selector: {loadtest.request.name: GET /}       # one request, by the name the tool records
selector:                                      # one request inside a group
  loadtest.group.name: [MyGroup]
  loadtest.request.name: MyRequest
selector:                                      # inside Payment, inside Checkout
  loadtest.group.name: [Checkout, Payment]
  loadtest.request.name: GET /test/id
selector:                                      # traversals of one group hierarchy (no request name)
  loadtest.group.name: [Checkout]
selector: {error.type: "*"}                    # present with any value — one statement per position
selector: {http.route: /api/v1/checkout}       # one endpoint, by route
```

| | |
|---|---|
| Keys | any string. Which attribute names are **admitted** is not enumerated by the schema and never will be — enumerating them would make every new attribute a change to the format. The schema names exactly one attribute, `loadtest.group.name`, and names it only to fix the shape of its value |
| Values | string, number or boolean. `null` is rejected. `loadtest.group.name` is the one exception: an array of strings, at least one element. An array under any other attribute is rejected |
| `loadtest.group.name` | an ordered list of recorded group names, outermost first, at any depth. Paired with `loadtest.request.name`, it names the request's enclosing groups; without `loadtest.request.name`, it selects **group traversals** of that exact hierarchy for group-level metrics (`loadtest.group.duration`, `loadtest.group.cumulated_duration`) and group counts/rates where a target supports them — independently of any single target. Each element is a literal recorded name — `"*"` excepted — so a group actually called `Checkout / Payment` is one element and not two. Matched by equality like every other value, which makes the list the whole hierarchy and not a prefix of it. `"*"` in an element is presence, as everywhere: a group at that position with any name, never a group whose recorded name is `*` |
| `"*"` | presence, not a glob. `{http.route: "/api/*"}` selects the literal string `/api/*`. On a requirement's `selector` it also quantifies: the requirement is stated once of each **request position** the selector admits — a position being a request's enclosing groups, in order, then its name, as the run records it. Not once per distinct value, and not once per occurrence: one name recorded under two different hierarchies is two positions and two statements, while the same name nested inside `[Checkout, Payment]` is one position however deep it sits, and one position hit a thousand times is one. So `{loadtest.request.name: "*"}` is one statement per recorded position where `{}` is one statement over all of them. Inside `bad` or `good` it does not quantify — those narrow a numerator, and a numerator is one number |

**Where a selector names a request, an absent `loadtest.group.name` means the empty hierarchy** —
the request has no enclosing group. That is the only rule a selector has beyond equality, and it is
what makes `{loadtest.request.name: POST /checkout}` a different set of requests from
`{loadtest.group.name: [Checkout], loadtest.request.name: POST /checkout}` rather than a set
containing it. The rule fires only where a request is named, so it needs no carve-out for the two
selectors that name none: `{}` names no request, and `"*"` is not a name, so neither is anchored and
both reach every request at any depth. That is also why the quantified selection reaches a scope
carrying no path — not by an exception written for one row, but because it spells no hierarchy.

Since a hierarchy is unbounded, the quantified selection **instantiates**: every position it ranges
over can be named by a singular selector of the same shape, at any depth, and expanding it by hand
yields the same statements. Before the list form it could not, because a singular selector reached
only depth zero.

One kind of position is the exception, and it is **unnameable rather than unrendered**: a request
whose recorded name is literally `*`, or one enclosed by a group recorded as `*`. `forAll()`
enumerates it like any other, and no singular selector can name it, because `"*"` is reserved as
presence everywhere it appears. That is a limitation of the value rather than of the hierarchy, and
it is what one spelling for "any" costs.

Everything above reads the same inside `bad` and `good`, which are selectors too — the same
equalities, the same list, the same rule about an absent hierarchy — save the quantifier. In
practice it reads inertly there: the only numerator any target renders is `{error.type: "*"}`,
which names no request.

A selector cannot otherwise say an attribute is **absent**. That is why `bad: {error.type: "*"}`
works and the mirror-image `good` does not — write the failed fraction and compare with `lte`. The
hierarchy is the exception because it is not a filter: a position is complete, or it is not a
position.

### `criteria` and `guards` — one shape, two meanings

Structurally identical. The difference is entirely in what a violation means:

- a violated **criterion** says *the system did not hold*;
- a violated **guard** says *the run did not happen as intended*.

```yaml
guards:
  - {name: reached-target-rate, aggregation: rate, op: gte, threshold: 200, unit: "{request}/s"}
criteria:
  - {metric: loadtest.request.duration, aggregation: p95, op: lte, threshold: 500, unit: ms}
```

> **Why guards are a construct and not a comment.** The most common lie in load testing reports is
> a test that was meant to push 200 rps, pushed 5, and shows a beautiful p95. Every criterion is
> green and the run measured nothing. None of the surveyed formats catches it. A guard is an
> ordinary checkable statement, so it fails where the target reports rather than passing quietly.
>
> It was going to yield a third outcome — *inconclusive*, "the test did not happen". That was
> withdrawn: no surveyed target has a third outcome, and a construct nothing can honour is a
> silent green of its own. What survives is the statement and the distinction.

### A predicate

| Key | Required | Type | Constraint |
|---|---|---|---|
| `aggregation` | **yes** | string | `avg` `min` `max` `count` `rate` `sum` `stddev`, or a percentile matching `^p\d{1,2}(\.\d+)?$` |
| `op` | **yes** | string | `lt` `lte` `gt` `gte` `eq` `neq` |
| `threshold` | **yes** | number | any number; not a string, so `"500ms"` is rejected |
| `unit` | **yes** | string | one of the seventeen below |
| `metric` | no | string | non-empty; not enumerated |
| `bad` | no | selector | mutually exclusive with `metric` and `good` |
| `good` | no | selector | mutually exclusive with `metric` and `bad` |
| `name` | no | string | as `metadata.name` |
| `displayName` | no | string | 1–200 characters |

**Four rules the schema enforces**, each a separate branch carrying its own description:

1. A metric is measured; a fraction is counted. Not both — `metric` with `bad` or with `good` is
   rejected.
2. At most one side of a fraction — `bad` with `good` is rejected.
3. A fraction has no percentile. With `bad` or `good`, `aggregation` is held to `rate` or `count`.
4. A percentile, mean or spread needs values, so it needs a metric. With a percentile or `avg`,
   `min`, `max`, `stddev`, `sum`, `metric` becomes required.

Note what rule 4 does *not* cover: `count` and `rate` are absent from it, which is what lets a
predicate carrying neither `metric` nor `bad` count the requests themselves.

**`aggregation`.** `p50`, `p95`, `p99`, `p99.9` and `p0.1` are all valid; **`p999` is not** — the
pattern allows at most two digits before the decimal point. Write `p99.9`. `avg` rather than `mean`:
that is the spelling in every format surveyed.

`rate` reads from the shape it is applied to, and a predicate has three. Over the requests
themselves it is per second — `count / window duration`, exactly `rate(..._count[…])` in Prometheus.
Over a fraction it is the share. Over a `metric` it is that metric's observations per second, which
equals the request rate only where every selected request carries one. One word, three readings, and
the shape decides: `bad`/`good` makes it a fraction, a `metric` makes it a measurement, neither
makes it the requests. One word for three is a wart, and it is cheaper than three words: a
second name would have to be chosen, defended and carried by every consumer, to distinguish
readings the predicate's own shape already distinguishes.

**`op`.** Words, not symbols — `<=` has to be parsed out of a string, and `>` needs escaping in half
the places a document travels through.

**`metric`.** What to measure of the selected requests. Any non-empty string. See *Names*, below.

**`bad` / `good`.** Makes the predicate a fraction. Both **narrow** the requirement's selection
rather than replacing it: the numerator is the selected requests that also match, the denominator is
the requirement's own selection, so it is never written twice.

```yaml
- {bad: {error.type: "*"}, aggregation: rate, op: lte, threshold: 5, unit: "%"}
```

**`name`.** Needed only when two predicates of one list would otherwise be indistinguishable.
Identity is the `name` if set, and the `aggregation` otherwise, and it must be unique
**within one list** — `criteria` and `guards` are counted apart:

```yaml
criteria:
  - {bad: {error.type: "*"}, aggregation: rate, op: lte, threshold: 5,   unit: "%"}
  - {name: request-rate,     aggregation: rate, op: lte, threshold: 400, unit: "{request}/s"}
# both identities would be "rate" — one is named, and either one could have been
```

A guard and a criterion may share an identity, because they are two lists.
`examples/the-run-held-up.yaml` states an unnamed `rate` guard beside an unnamed `rate` criterion
and is correct: one says the run reached the load it assumed, the other says what share of it
failed, and the shape of each is what tells them apart. JSON Schema cannot express the fallback, so
uniqueness is checked by `scripts/verify.sh`.

### `displayName` — optional, and inert

Free text, any script, 1 to 200 characters, allowed on `metadata`, on a requirement and on a
predicate — **not** on `spec`. `name` is restricted so a machine can point at it; `displayName` is
for a person to read. Nothing selected, measured or compared depends on it.

Keep it to the quantity, never the answer:

```yaml
- {displayName: 99th percentile, aggregation: p99, op: lte, threshold: 500, unit: ms}  # yes
- {displayName: 99th percentile under 500 ms, ...}                                     # no
```

The second is a second copy of `threshold`, and it stops being true the first time the threshold
moves. 200 characters is the bound because a display name needing more than that is prose, and prose
belongs in `annotations` where nothing pretends it is a name.

---

## Units

Closed enumeration, seventeen values, a subset of UCUM. **Required on every predicate.**

| Group | Values | Canonical |
|---|---|---|
| Time | `ns` `us` `ms` `s` `min` `h` | `s` |
| Fraction | `%` `1` | `1` |
| Data | `By` `KiBy` `MiBy` `GiBy` | `By` |
| Counts | `{request}` `{request}/s` `{iteration}` `{iteration}/s` `{vu}` | — |

Thresholds are written in convenient units — `threshold: 500, unit: ms` — and comparison happens
after canonicalisation. That removes the principal source of order-of-magnitude errors: the
conventions demand seconds, every tool reports milliseconds.

Binary data prefixes only. Decimal ones (`kB`, `MB`) are deliberately absent: letting `KiBy` and
`kB` coexist invites 2.4 % discrepancies. `{request}/s` rather than `rps`: unfamiliar, but it needs
no separate dictionary of abbreviations.

> **Why the unit is mandatory, and why the list is closed.** `0.1` without a unit reads equally well
> as one tenth and one thousandth; [OpenSLO v1](https://openslo.com/schema/v1/slo/) answers that
> with two mutually exclusive fields (`target` / `targetPercent`, checked 2026-12-10), while this
> format answers it with one. And a closed enumeration catches `mss` in your editor rather than in a
> report — full UCUM would need a grammar parser to reject the same typo, which is the string-DSL
> mistake wearing a different hat.

**A limitation, recorded rather than implied**: the schema does **not** check that a unit fits the
aggregation. An error share written in `ms`, or a p95 of a duration in `{vu}`, validates. Part of
that is reachable — the schema knows which of the three shapes a predicate is — and part is not,
because the schema deliberately does not know that `loadtest.request.duration` is a time.

---

## Names

Metric and attribute names are **borrowed from OpenTelemetry wherever an equivalent exists**, never
invented. Names of our own are permitted only under `loadtest.*`, and only where semconv has none.
Aliases and second spellings are forbidden. Derived quantities — throughput and error rate — must
not become metrics; they are computed by aggregation from metrics that already exist.

The payoff is not tidiness: a report written in borrowed names correlates with the traces of the
same run without glue, because both sides already agree on what an endpoint is called.

### Metrics

| Name | Unit | Role |
|---|---|---|
| `loadtest.request.duration` | `s` | the primary latency metric: the duration of one recorded operation, by the generator's own clock. The protocol is an attribute of the operation, not part of the measurement |
| `loadtest.group.duration` | `s` | the wall-clock duration of one traversal of a group, from entry to exit, including pauses and timers |
| `loadtest.group.cumulated_duration` | `s` | the cumulated duration of the operations enclosed by one traversal of a group, excluding pauses and timers (tools differ on concurrent child operations — see § *What any tool can actually run*) |
| `http.client.request.body.size` | `By` | volume sent |
| `http.client.response.body.size` | `By` | volume received |
| `http.server.request.duration` | `s` | when a requirement is stated over the system's own data rather than the generator's |

**Vantage point is not a detail.** A load generator measures latency as a client; a production stack
usually measures it as a server. The two numbers are not comparable, and letting one stand in for
the other is the failure this format exists to prevent.

**Which is why the first three names are ours.** The rule is to borrow from semantic conventions
wherever an equivalent exists — and **equivalent means the quantity, not the string**. semconv has a
string for an HTTP client request duration; it has no name for *the duration of any recorded
operation, whatever produced it, by the generator's own clock*, which is the quantity a load
generator actually measures. Worse, `http.client.request.duration` is published today by production
instrumentation and by any OpenTelemetry HTTP client, where `client` means the instrumented calling
service. Borrowing it would let a requirement document and a production dashboard carry one string
for two measurements — the substitution the paragraph above says this format exists to prevent,
committed by the naming rule meant to prevent it. Where a convention's name would import a producer this format is not,
semconv has no equivalent for what is being measured, so the rule already permits a `loadtest.*`
name: the prefix is the vantage statement. That is a reading of *equivalent*, not a second rule —
what may be minted is still only what the naming rule above permits (`loadtest.*`, and only where
semconv has no equivalent).

`http.client.request.duration` was that name until v0.8.0 and is **retired**, not aliased. Aliasing
would make it definitionally mean "any recorded operation", so a document reading
`metric: http.client.request.duration` over a Kafka run would be conformant and false — the defect
enshrined rather than closed. The three names that remain keep theirs: the body sizes are volumes,
and `http.server.request.duration` is the one name here whose whole point is a **different** vantage,
so nothing about it is borrowed under a false pretence.

**What these six names do not cover**, because the gap is a whole class of requirement rather than
an edge case. A load generator records a duration for things that are not one HTTP client request,
and the two cases are not the same case:

- **An operation on another protocol** — a database call, a message, a remote call. Semantic
  conventions name those, so the rule above already applies: borrow the name, and the document is
  valid. It will not appear in [`examples/`](examples/), because no rendering of one has been
  checked and dated and § *What any tool can actually run* lists only what has.
- **A span an author bracketed** — a business transaction across several requests plus think time.
  Where a target records that span as a **group**, `loadtest.group.duration` names its wall-clock
  duration (including pauses and timers) and `loadtest.group.cumulated_duration` names the sum of
  its enclosed operations' durations (excluding pauses and timers). Where it does not, nothing does,
  and `loadtest.request.duration` is not that name: it is the duration of one recorded operation,
  and writing it for a transaction states something false about what was measured.

The second is narrowed rather than closed, and what remains is recorded as a gap. **The bar for
minting stayed where it was** — under Principle IX, a `RequirementSet` construct requires an exact
assertion in at least one surveyed target (and not solely to reach one target's feature), while
additional tools that merely record the quantity support post-run evaluation (`EvaluationReport`,
not yet implemented in this repository):

- **`loadtest.group.cumulated_duration`:** natively assertable in Gatling `<= 3.16` assertions
  (`groupCumulatedResponseTimeGeneralStats`, sourced below; note the concurrent resource-batch
  difference in § *Gatling*) and in Gatling `3.17.0` SLOs
  ([`Slo.scala`](https://github.com/gatling/gatling/blob/v3.17.0/gatling-core/src/main/scala/io/gatling/core/slo/Slo.scala),
  [`SloCode.scala`](https://github.com/gatling/gatling/blob/v3.17.0/gatling-core/src/main/scala/io/gatling/core/slo/SloCode.scala),
  [`LogFileData.scala`](https://github.com/gatling/gatling/blob/v3.17.0/gatling-charts/src/main/scala/io/gatling/charts/stats/LogFileData.scala),
  [`SloMessages.scala`](https://github.com/gatling/gatling/blob/v3.17.0/gatling-charts/src/main/scala/io/gatling/charts/slo/SloMessages.scala),
  checked `2026-12-21`). Also recorded (not natively asserted) by Apache JMeter `rel/v5.6.3`
  `Transaction Controller` under default `includeTimers=false` (checked `2026-12-21`; see
  § *JMeter*).
- **`loadtest.group.duration`:** natively assertable in Grafana k6 `v2.4.0` (`group_duration`
  thresholds emit wall-clock `end.Sub(start)` including `sleep()`:
  [`metrics/builtin.go`](https://github.com/grafana/k6/blob/v2.4.0/metrics/builtin.go),
  [`internal/js/modules/k6/k6.go`](https://github.com/grafana/k6/blob/v2.4.0/internal/js/modules/k6/k6.go#L103-L148),
  [`internal/js/modules/k6/asyncgroup.go`](https://github.com/grafana/k6/blob/v2.4.0/internal/js/modules/k6/asyncgroup.go#L33-L43),
  checked `2026-12-21`; a full k6 target section is not published here yet) and in Gatling
  `3.17.0` Enterprise (`slo.group(...).duration`, checked `2026-12-21`). Also recorded (not natively
  asserted) in Gatling `simulation.log` and in Apache JMeter `rel/v5.6.3` `Transaction Controller`
  (with mode-specific caveats in § *JMeter*).

A span no tool brackets for you is still a vocabulary of one, and what it would take is argued
under `ideas/`, which this page does not link into.

### Selection attributes

`http.request.method`, `http.route`, `url.template`, `server.address`, `server.port`,
`http.response.status_code`, `error.type`, `network.protocol.version` — all taken verbatim.

`error.type: "*"` is how "an error" is expressed, and why there is no errors metric. OpenTelemetry
does not have one either.

### Addressing a request

| | `http.route` | `loadtest.request.name` |
|---|---|---|
| Portable across tools | yes | no — the name is arbitrary |
| Correlates with production metrics | yes | no |
| Actually emitted by load generators | almost none | all of them |

`http.route` is the better answer and almost nothing emits it. `loadtest.request.name` — k6's `name`
tag, Gatling's request name, JMeter's sampler label — is the honest fallback, at the cost that such
a document does not travel between tools unchanged.

**`loadtest.request.name` and `loadtest.group.name` are not OpenTelemetry names.** They belong to a
proposed `loadtest.*` namespace that has been submitted nowhere and that nothing emits under that
spelling. Three of the four documents in [`examples/`](examples/) depend on them
(`the-run-held-up.yaml` uses `selector: {}`), because they are the only way any real load generator
lets you address a request. That is a debt, recorded here rather than hidden: the corpus leans on a
vocabulary no standard carries.

---

## Writing one

Start from [`examples/`](examples/) and validate:

```bash
bash scripts/verify.sh
```

It needs `jv` ([`santhosh-tekuri/jsonschema/cmd/jv`](https://github.com/santhosh-tekuri/jsonschema)),
`yq` ([`mikefarah/yq`](https://github.com/mikefarah/yq) v4), and `jq`. The schemas are ordinary
Draft 2020-12 files, so any validator in any language will do, and an editor with YAML schema
support will complete the fields as you type — every definition carries `examples` for exactly
that.

To validate one document using only a copy of the schema file (outside the repository), pass the
schema and the document to `jv`:

```bash
jv schema/opennfr.io/v1/requirementset.schema.json my-requirements.yaml
jv schema/opennfr.io/v1/evaluationreport.schema.json my-report.yaml
```

`jv` exits non-zero when the document is invalid, so `… && deploy` does what you expect. A
validator that prints errors and returns success is the silent green this format argues
against, and it would be an odd thing for this page to hand you.

### What you will see when it is wrong

| You wrote | Message (`jv`) |
|---|---|
| `agregation:` | `missing property 'aggregation'` |
| `p95` with no `metric` | `missing property 'metric'` |
| `p95` with `bad` | `value must be one of 'rate', 'count'` |
| `metric` and `bad` together | `not failed` |
| `unit: mss` | `value must be one of 'ns', 'us', 'ms', ...` |
| `op: "<="` | `value must be one of 'lt', 'lte', 'gt', 'gte', 'eq', 'neq'` |
| `threshold: "500ms"` | `got string, want number` |
| `name: Checkout` | `does not match pattern` |
| a requirement with no `selector` | `missing property 'selector'` |
| `criteria: []` | `minItems: got 0, want 1` |

One mistake is usually one message. A misspelled key is the exception, and both of its messages
name the same typo: `additional properties 'agregation' not allowed` beside
`missing property 'aggregation'`. Where a mistake breaks two rules at once — `p95` with
`bad` is both a percentile over a fraction and a percentile with no metric — you get one message
per rule, and both are real.

### What the schema does not check

- **That the unit fits the aggregation.** See *Units*, above.
- **That a metric or attribute name exists**, anywhere. Deliberate.
- **That a threshold is sensible.** `threshold: -5` for a duration validates; `neq` and `gte` make a
  negative threshold meaningful in principle.
- **That two predicates have distinct identities.** The gate checks it; the schema cannot.
- **Anything about a run.** It validates a document. Nothing here executes one.

---

## What any tool can actually run

The format is deliberately wider than anything available can execute, and the gap is worth
knowing before you write a document you cannot run.

### Gatling

**Gatling** is the target with a waiting counterparty. These tables are the specification for the
upcoming Go SDK reach checker (`opennfr/reach`) and are no longer duplicated in bash inside
`scripts/verify.sh`.

**Sourced** to Gatling v3.15.1's `AssertionSupport.scala`, `AssertionBuilders.scala`,
`AssertionPathParts.scala` and `AssertionModel.scala`. **Checked 2026-08-20**, and re-checked
2026-08-24 for the scope rows: `AssertionSupport.scala` has three scopes and no more — `Global`,
`ForAll`, `Details(parts)` — and only `Details` carries author strings, so `ForAll` takes no path.

A predicate that is not in the **can** column may not appear in a published example. It may still
appear in a document somebody writes — the format is not narrowed.

#### Selection

Gatling's assertion scope is `Global`, `ForAll`, or `Details(parts)` where `parts` is a path of
recorded group and request names. Nothing else is addressable — not a route, not a method, not a
status code, not an error type.

A selector matches a row on its keys **and** on its values. Partitioning this axis by key set alone
leaves the value free, and the value is what a renderer emits.

`"*"` says the attribute is present, and on a requirement's selector that it quantifies — a
statement about the format, whose home is § `selector` above. Here it is only mapped: the
quantifier reaches `forAll()`, and `{}` stays the pooled reading. The two are different
requirements — "the average endpoint is fast" against "no endpoint is slow" — and the table keeps
them apart.

| OpenNFR selector | Gatling | |
|---|---|---|
| `{}` | `global` | **can** |
| `{loadtest.request.name: X}`, `X` a string other than `"*"` | `details("X")` | **can** — **the request named `X` with no enclosing group**, which is what a one-part path resolves against. `X` is a path part, never a pattern |
| `{loadtest.group.name: [G₁, …, Gₙ], loadtest.request.name: X}`, every part a string other than `"*"` | `details("G₁" / … / "Gₙ" / "X")` | **can** — **the request named `X` whose hierarchy is exactly `G₁…Gₙ`**, at any depth |
| `{loadtest.request.name: "*"}` | `forAll()` | **can** — one statement per **request position** the run records, at any depth, not one number over all of them. `allRequestPaths()` `collect`s only the request keys of a map, so groups are discarded and each (hierarchy, name) pair appears exactly once |
| `{loadtest.group.name: [G₁, …, Gₙ], loadtest.request.name: "*"}` | — | **cannot** — no scope both quantifies and carries a path, so "every request inside one group" has no correspondence |
| `{loadtest.group.name: [..., "*", ...]}`, with or without a request name | — | **cannot** — a group at that position with any name, and no scope carries a wildcard path part |
| `loadtest.group.name` as a string, or `[]` | — | rejected by the **schema** before this table is reached: a hierarchy has one spelling, and "no enclosing group" is said by omitting the key. The gate carries the same two rejections, so each is probed |
| `{loadtest.group.name: [G₁, …, Gₙ]}`, no request name, every part a string other than `"*"` | `details("G₁" / … / "Gₙ")`, resolving to a **group** | **can**, and **only** paired with `loadtest.group.cumulated_duration` — Gatling `<= 3.16` assertions read only the group's cumulated response time (excluding pauses) and nothing else: neither wall-clock `loadtest.group.duration`, nor a duration of the enclosed requests individually, nor a count of them. A predicate carrying `loadtest.group.duration`, `loadtest.request.duration`, any other metric, or no metric at all is refused under this selection |
| any path value that is not a string | — | **cannot** — a path is `AssertionPathParts(parts: List[String])`. `{loadtest.request.name: 200}` and `{loadtest.request.name: "200"}` are different documents and only the second is renderable |
| `{http.route: ...}` | — | **cannot** |
| `{http.request.method: ...}` | — | **cannot** |
| `{http.response.status_code: ...}` | — | **cannot** |
| any other attribute | — | **cannot** |

**The three `details(...)` rows carry a precondition: the rendered path must not name both a
request and a group.** For the two request rows that means the path must not also be the full
hierarchy of a recorded group; for the group row it runs the other way — the path must not also be
the full path of a recorded request, or a document asserting `loadtest.group.cumulated_duration` can measure
that request's response time instead. Where either holds, Gatling's own resolution is unspecified.
`LogFileData.findPathByParts` is a single `collectFirst` over the keys of a `mutable.HashMap`
holding request paths and group paths together, so which one matches depends on hash order — and
where the group wins, the assertion measures that group's **cumulated** response time rather than
the request's, a different quantity under the same metric name. *(Read from source 2026-08-25 at
`v3.15.1` and `v3.13.5`, where the method is identical. That the outcome also shifts as unrelated
requests are added is a replication of the three case classes on the pinned Scala version, not a
reading of Gatling.)*

The rows do not say which of the two they denote, because Gatling does not. Nothing in its
assertion API consumes a "a request, not a group" distinction, and whether a run records such a
group is not knowable when a document is written, so this is recorded as a fact about the target
rather than legislated around. `forAll()` is immune: it never calls `findPathByParts`.

**A requirement's guards are quantified with its criteria**, because the selector is written once
and binds both. A guard under `{loadtest.request.name: "*"}` renders `forAll().requestsPerSec…` and
states its condition of each position rather than of the run — and on a run that recorded nothing it
expands to zero assertions and passes. The guard that says the run happened has to sit on a `{}`
requirement, and today it cannot sit there alone: `criteria` is required and non-empty
([#61](https://github.com/galax-io/opennfr/issues/61)).

**The value is part of the correspondence, not a detail of it.** An earlier draft partitioned this
axis by key set alone, and the gate written from it approved `{loadtest.request.name: "*"}` — which
this table then rendered as a request literally named `*`, a path matching nothing, failing the run
for a reason unrelated to what was asserted. The fraction axis learned the same lesson about `bad`,
one table down.

#### Metrics

| OpenNFR `metric` | Gatling | |
|---|---|---|
| `loadtest.request.duration` | `responseTime` | **can** — under any selection the Selection axis admits **except** a hierarchy with no request name, which resolves to a group and has no request statistics of its own |
| `loadtest.group.cumulated_duration` | `groupCumulatedResponseTimeGeneralStats` | **can** (with concurrency caveat) — and **only** under `{loadtest.group.name: [G₁, …, Gₙ]}` with no request name. Excludes pauses inside a group. For sequential requests it matches the sum of enclosed operation durations; for a concurrent HTTP `.resources(...)` batch, Gatling records the batch as **one elapsed interval** rather than summing overlapping resources ([`ResourceAggregator.scala` `v3.16.0`](https://github.com/gatling/gatling/blob/v3.16.0/gatling-http/src/main/scala/io/gatling/http/fetch/ResourceAggregator.scala#L177-L190), [`v3.17.0`](https://github.com/gatling/gatling/blob/v3.17.0/gatling-http/src/main/scala/io/gatling/http/fetch/ResourceAggregator.scala#L178-L188), [`Session.scala` `v3.17.0`](https://github.com/gatling/gatling/blob/v3.17.0/gatling-core/src/main/scala/io/gatling/core/session/Session.scala#L216-L225), checked `2026-12-21`), and `simulation.log` stores that same aggregate |
| `loadtest.group.duration` | — | **cannot** in Gatling `<= 3.16` assertions — `LogFileData.groupDurationGeneralStats` is absent from `AssertionStatsRepository`, and `gatling.charting.useGroupDurationMetric` reaches report charts only. In Gatling `3.17.0` SLOs, `slo.group(...).duration` (`SloMeasure.Duration`) is Gatling Enterprise only and yields `SloResult.NotEvaluated` (`N/A`) in OSS without failing the run. `simulation.log` records both wall-clock and accumulated group timings for external post-run evaluators (none implemented in this repository yet) |
| `http.client.request.duration` | — | **cannot** — **retired in v0.8.0** and not aliased. It named the vantage, the protocol and the granularity in one string when a load generator fixes only the first, and it is published by producers this format is not, so one string could carry two measurements. § *Names* has the argument |
| `http.client.request.body.size`, `http.client.response.body.size` | — | **cannot** — the assertion DSL reaches response time and request counts only |
| any other | — | **cannot** — `loadtest.request.duration` and `loadtest.group.cumulated_duration` are the only metrics whose Gatling `<= 3.16` assertion rendering has been checked and dated, and nothing else has been. Three different cases sit under this row and § *Names* separates them: a measurement taken at another vantage point, which the vantage-point rule refuses outright; a name a convention already carries for another protocol's operation, which is a valid document with no dated rendering; and a duration recorded for a span an author bracketed that no target records as a group, which has no name at all |

**Sourced** for the three `loadtest.*` rows above (Gatling `<= 3.16`) to `io.gatling.shared.model.assertion.AssertionStatsRepository`,
read with `javap` from `gatling-shared-model` 0.0.11 and `gatling-charts` 3.13.5 — the release
Gatling **3.13.5** pins. **Checked 2026-08-31.** The interface carries four methods and two of them
are statistics: `requestGeneralStats` and `groupCumulatedResponseTimeGeneralStats`. The wall-clock
quantity is computed — `LogFileData.groupDurationGeneralStats` — and is **absent from the
interface**, so no assertion can reach it and no configuration makes it assertable. Both statistics
return one `Stats(min: Int, max: Int, count: Long, mean: Int, stdDev: Int, percentile, …)`, which is
why a group admits the same aggregations, units and integer-threshold rule as a request.

*Carried from [#89](https://github.com/galax-io/opennfr/issues/89) and not re-read here*:
`gatling.charting.useGroupDurationMetric` (default `false`) reaches the report generator only, never
the assertion path, so a run with it set shows wall clock in its charts while its assertions judged
cumulated response time. It is consistent with what was read — the flag cannot change an assertion
that has no access to the quantity it selects — but it is that issue's reading, dated to it.

**Gatling `3.17.0` SLO API note (checked `2026-12-21`):** sourced to
[`Slo.scala`](https://github.com/gatling/gatling/blob/v3.17.0/gatling-core/src/main/scala/io/gatling/core/slo/Slo.scala),
[`SloCode.scala`](https://github.com/gatling/gatling/blob/v3.17.0/gatling-core/src/main/scala/io/gatling/core/slo/SloCode.scala),
[`SloMessages.scala`](https://github.com/gatling/gatling/blob/v3.17.0/gatling-charts/src/main/scala/io/gatling/charts/slo/SloMessages.scala),
[`LogFileData.scala`](https://github.com/gatling/gatling/blob/v3.17.0/gatling-charts/src/main/scala/io/gatling/charts/stats/LogFileData.scala),
[`ResourceAggregator.scala`](https://github.com/gatling/gatling/blob/v3.17.0/gatling-http/src/main/scala/io/gatling/http/fetch/ResourceAggregator.scala#L178-L188),
and [`Session.scala`](https://github.com/gatling/gatling/blob/v3.17.0/gatling-core/src/main/scala/io/gatling/core/session/Session.scala#L216-L225)
at tag `v3.17.0`. The new `GroupScope` splits the two quantities explicitly into `activeTime`
(`SloMeasure.ActiveTime`, backed by `groupCumulatedResponseTimeGeneralStats`, evaluated in OSS and
Enterprise — corresponding to `loadtest.group.cumulated_duration` with the same concurrent HTTP
resource-batch behavior above, and the target of legacy group assertions) and `duration`
(`SloMeasure.Duration`, wall-clock including pauses, Gatling Enterprise only — OSS emits
`SloResult.NotEvaluated` / `N/A` without failing the run — corresponding to
`loadtest.group.duration`). The tables in this section describe the Gatling `<= 3.16` assertion
DSL; a separate target profile for `3.17+` SLOs is tracked outside this change.

#### Aggregations

Over a metric:

| | Gatling | |
|---|---|---|
| any percentile the schema admits — `^p\d{1,2}(\.\d+)?$` | `responseTime.percentile(n)` | **can** — target is `Int` milliseconds, so a fractional millisecond is not representable |
| `max`, `min` | `responseTime.max` / `.min` | **can** |
| `avg` | `responseTime.mean` | **can** |
| `stddev` | `responseTime.stdDev` | **can** |
| `sum` | — | **cannot** — `responseTime` offers no sum and no arithmetic that would produce one |
| `count` | — | **cannot** — none of the rows above is a count, and `allRequests.count` is the row *below*: it counts requests, not what a metric carries, and the two differ wherever a metric is not recorded for every request |
| `rate` | — | **cannot** — the same, one row down: `requestsPerSec` is a rate of requests, and no row here is a rate of a metric's own observations |

The statistic named in the **can** rows is the one `loadtest.request.duration` resolves to.
`loadtest.group.cumulated_duration` takes the **same four can rows** through the **same**
`responseTime` builder entry point — `details(groupPath).responseTime.percentile(n)`, `.max`,
`.min`, `.mean`, `.stdDev`
([`AssertionBuilders.scala` `v3.16.0`](https://github.com/gatling/gatling/blob/v3.16.0/gatling-core/src/main/scala/io/gatling/core/assertion/AssertionBuilders.scala#L22-L42),
checked `2026-12-21`). There is no separate `groupCumulatedResponseTime` DSL method; resolving
`groupPath` to `StatsPath.Group` redirects `responseTime` to `groupCumulatedResponseTimeGeneralStats`
internally, and both return `Stats(min: Int, max: Int, count: Long, mean: Int, stdDev: Int,
percentile, …)`, so the aggregations, the units, and the integer target are shared.

The percentile row is the pattern and not a range, because a row is matched exactly and a range is
not something a predicate matches. `p1`, `p10` and `p99.99` are all decidable from it, and all three
are what the gate and `percentile(Double)` already accept. `p100` falls outside the pattern — the
integer part is capped at two digits — and needs no row: the quantity it names, the slowest observed
request, is `max`.

Over the requests themselves, with no `metric` and no `bad`/`good`:

| | Gatling | |
|---|---|---|
| `count` | `allRequests.count` | **can** |
| `rate` | `requestsPerSec` | **can** — a `Double` target |

Over a fraction, with `bad` or `good`:

| | Gatling | |
|---|---|---|
| `rate` with `bad: {error.type: "*"}` | `failedRequests.percent` | **can** — percent, 0..100, not a 0..1 rate |
| `count` with `bad: {error.type: "*"}` | `failedRequests.count` | **can** |
| any narrower `bad` — a status code, an error class | — | **cannot**. `failedRequests` counts KO and nothing else; a filtered numerator has no correspondence |
| `bad: {}` | — | **cannot**. Its numerator is every selected request, which is the denominator |
| `good` in any form | — | **cannot**. `successfulRequests` exists, and no OpenNFR fraction corresponds to it, for the reason § `selector` gives |
| a percentile of a fraction | — | rejected by the schema before it reaches a target |

**The numerator is part of the correspondence, not a detail of it.** An earlier draft of this
contract listed the fraction shape without constraining `bad`, and the gate written from it
accepted `bad: {}` and arbitrary status-code filters. Neither has a `failedRequests` equivalent, so
a renderer meeting one has to pick the nearest available number and has nowhere to say it picked
one. The document asks for a share of a named failure and the run reports a share of something
else.

#### Operators

| OpenNFR `op` | Gatling | |
|---|---|---|
| `lt`, `lte`, `gt`, `gte` | `lt`, `lte`, `gt`, `gte` | **can** |
| `eq` | `is` | **can** |
| `neq` | — | **cannot** — conditions are `lt`, `lte`, `gt`, `gte`, `between`, `around`, `deviatesAround`, `is`, `in`. There is no negation, and `in` over the complement of a continuous quantity is not expressible |

#### Units

Units are per statistic, not a shared pool: a unit valid for one statistic is not thereby valid
for another. A percentile in `%` is not a Gatling assertion.

| Statistic | Accepts | Native | Target |
|---|---|---|---|
| `responseTime.*` | `ns`, `us`, `ms`, `s`, `min`, `h` | milliseconds | **`Int`** |
| `groupCumulatedResponseTime.*` | `ns`, `us`, `ms`, `s`, `min`, `h` | milliseconds | **`Int`** |
| `failedRequests.percent` | `%`, `1` | percent, 0..100 | `Double` |
| `allRequests.count`, `failedRequests.count` | `{request}` | count | **`Long`** |
| `requestsPerSec` | `{request}/s` | per second | `Double` |
| — | `By`, `KiBy`, `MiBy`, `GiBy`, `{iteration}`, `{iteration}/s`, `{vu}` | — | not reachable through any assertable statistic |

The last row is **derived**: it is the enumeration in § *Units* above minus every unit a statistic
here reaches. Add a unit to the format and it belongs in that enumeration; whether it appears here
follows, and is not a second decision. Seventeen units, ten reached, seven left — and the reason
the last row gives is true of all seven: no assertable statistic carries bytes, and nothing counts
iterations or virtual users.

**The four finer durations are not an exception to the whole-number rule; they are newly subject to
it.** `responseTime.*` is a duration statistic whose native unit is milliseconds, and the same
exact arithmetic that converts `s` converts the other four: `2000000 ns` is 2 ms, `1500000 us` is
1500 ms, `2 min` is 120000 ms, `1 h` is 3600000 ms — no rounding, nothing approximated. Where the
conversion is not whole the rule below refuses it, and refuses it for that reason rather than for
the unit: `1500 ns` is 3/2000 ms and `1 us` is 1/1000 ms, both unrenderable. Until v0.9.0 all four
were refused as unreachable, which was true of the seven above them and never of these.

**`Target` is the type of the DSL entry point that reaches the statistic, not a property of the
statistic itself** — a distinction the column did not draw and one of its cells got wrong.
`AssertionWithPathAndTimeMetric.{min,max,mean,stdDev,percentile}` return
`AssertionWithPathAndTarget[Int]`; `AssertionWithPathAndCountMetric.count` returns
`AssertionWithPathAndTarget[`**`Long`**`]`, not `Int`; `.percent` and `AssertionWithPath.requestsPerSec`
return `[Double]`.

**`groupCumulatedResponseTime.*` has no entry point of its own, and its row is sourced through the
one that does.** `AssertionWithPath` carries exactly `responseTime`, `allRequests`,
`failedRequests`, `successfulRequests` and `requestsPerSec`, and `TimeMetric` has exactly one
variant, `ResponseTime` — so nothing in the builder names the group statistic. What selects it is
the **path**: `AssertionValidator` resolves a path that matches a recorded group to
`StatsPath.Group` and reads `groupCumulatedResponseTimeGeneralStats`, where a request path reads
`requestGeneralStats`. The row's `Int` is therefore `responseTime`'s, reached by
`AssertionWithPathAndTimeMetric` and redirected by resolution — which is also why § *Selection*'s
precondition that a rendered path must not name both a request and a group is load-bearing rather
than fussy. The type is consumed at the boundary — `lt(threshold: T)` calls
`numeric.toDouble(threshold)` — and the `Assertion` produced carries a `double` in every
`Condition`, so a renderer that constructs the assertion model itself never passes through the
typed builder. **The rule below is not relaxed for it.** Reach is a property of the target, not of
how a renderer happens to be built, and a table that said otherwise would describe implementations
rather than Gatling.

**Sourced** to `AssertionBuilders.scala` from `gatling-core` **3.13.5**, to
`io.gatling.javaapi.core.Assertion$WithPathAndTimeMetric` from `gatling-core-java` **3.13.5**
(`max()` returns `WithPathAndTarget<Integer>`, so the Java DSL is Int-typed too), and to
`Condition$Lt` / `Condition$Between` from `gatling-shared-model_2.13` **0.0.11** — the release
Gatling 3.13.5 pins. **Checked 2026-09-01.** That is a different version from the **3.15.1** this
section's header carries, and it is named rather than rounded to match it.

**The conversion is exact decimal arithmetic on the value the threshold denotes**, never binary
floating-point multiplication. `threshold: 1.001, unit: s` is 1001 ms and renders; a renderer that
multiplies the parsed double computes 1000.9999999999999 and refuses, and the two disagree on every
sub-millisecond budget written in seconds. A renderer that has already parsed the threshold into a
binary float conforms by recovering the shortest decimal that round-trips that float and computing
exactly from there — that decimal is the literal's value for any threshold of at most fifteen
significant digits, which is far more precision than a threshold carries. **Retaining the
document's source text is not required**, and must not be: JSON and YAML parsers discard it.

**Where the target is integral, the threshold converted to the native unit must be a whole
number, and must be one the target holds.** `threshold: 0.5, unit: ms` is unrenderable;
`threshold: 0.5, unit: s` is 500 ms and is fine; `aggregation: count, threshold: 20.5` is
unrenderable for the same reason — the rule is about the target holding no fraction, and `Int` and
`Long` both qualify. Rounding is not an option: it moves the bar the author wrote, so the document
states one limit and the run enforces another, and the report names neither.

**The range is part of it and not a separate rule.** A converted threshold can be a whole number
and still be one no target carries: `threshold: 2149200, unit: s` is exactly 2 149 200 000 ms, and
the `Int` above tops out at 2 147 483 647, so it is unrenderable. The bound follows the row:
milliseconds against `Int`, counts against `Long`. It is stated here rather than left to a renderer
to discover at the point it overflows — and the four finer duration units make it ordinary rather
than exotic, since `597 h` and `35820 min` are the same quantity spelled in units a soak run
actually uses.

#### Identity

A predicate's identity — its `name`, or the `aggregation` standing in where no `name` is set — is
what tells it from the other predicates in its list. This axis is the one that decides nothing:
every predicate below is assertable, and the verdict says what becomes of the key when the predicate
is rendered, not whether the statement runs.

| OpenNFR | Gatling | |
|---|---|---|
| `name`, and the `aggregation` that stands in for it | — | **not carried** — `Assertion` is `(path, target, condition)`, and no field of it holds a label. The predicate renders; the key does not travel with it, and two requirements that select the same requests and state the same criterion render to equal `Assertion` values |
| `displayName` | — | **not carried**, and nothing is lost by it: the key is inert. Nothing selected, measured or compared depends on it, so a target that drops it drops nothing the format claims |

**not carried** is a third verdict and says what neither of the others can: the predicate renders,
and the key does not travel into what it renders to. It is not **cannot** — a predicate carrying a
`name` is assertable, and a renderer refusing one would be narrowing the format to what a target
happens to carry.

**Sourced** to `io.gatling.commons.stats.assertion.Assertion`, read with `javap` from
`gatling-shared-model` 0.0.11 — the release Gatling **3.13.5** pins. **Checked 2026-08-31.** That is
a different version from the **3.15.1** the four sources above were read at, and it is named rather
than rounded to match them: 3.15.1 was not available where this was checked. `Assertion` is
byte-identical in the release Gatling 3.11.5 pins, so the shape held across two minors — which is
what is known, and is not a claim about a third.

#### Two things Gatling cannot do at all

- **Abort a run on a violated assertion.** Assertions are evaluated after the run.
- **Fail on absent data in one case.** A `forAll()` assertion — the Selection row for
  `{loadtest.request.name: "*"}` — expands to the requests observed; if none were observed it
  yields zero results and the run exits successfully, because nothing failed and nothing was
  checked. A `details(...)` path that matches nothing behaves the opposite way and fails with a
  resolution error. Both are recorded because the difference reads as an inconsistency otherwise.
  Neither is compensated for here: a document is not obliged to carry a guard and the gate does not
  require one. This is a fact about the target, and recording one is not the same as legislating
  around it.

#### How these tables are applied

**The tables partition each axis.** A predicate is assertable only if it matches a row exactly;
anything unlisted is rejected. All nine of a predicate's keys have a row: seven decide whether it is
assertable — `metric`, `aggregation`, `op`, `threshold`, `unit`, `bad`, `good` — and the two on the
Identity axis do not, which is why their verdict is **not carried** rather than **can** or
**cannot**. **One pair is judged jointly, and it is the only one.** A hierarchy with no request name and the
metric `loadtest.group.cumulated_duration` admit each other and nothing else: the selection resolves to a
group, and a group's only assertable statistic is its cumulated response time. Every other axis
decides alone, and this one says so rather than leaving a renderer to discover that two **can** rows
do not compose. That direction is load-bearing. The first implementation was
written as a denylist — reject `sum`, reject `neq`, accept the rest — and defaulting to *allow*
is what let four unrenderable shapes through: a filtered `bad`, an empty `bad`, a percentile in
percent, and a fractional millisecond. A gap in these tables must fail the corpus, not pass it.

**The published corpus is restricted to that. The format is not.** `http.route`, `sum` and `neq`
are valid and no example uses them, because an example nothing can execute teaches a shape nobody
can use. The published `RequirementSet` examples follow these tables; automated target-reach
enforcement belongs in the Go SDK rather than `scripts/verify.sh`, which checks schemas and
corpus invariants without narrowing the format to one tool's feature set.

### JMeter

**Apache JMeter is not an assertion-first target for aggregate OpenNFR criteria.** OpenNFR does
not render `RequirementSet` documents into `.jmx` assertions, and does not present a post-run
harness under a native "JMeter" assertion label.

**Sourced (checked 2026-12-21):**

- **Apache JMeter `rel/v5.6.3`** (`xdocs/usermanual/component_reference.xml`): all 15 built-in
  assertion components (`Response Assertion`, `Duration Assertion`, `Size Assertion`,
  `XML Assertion`, `BeanShell Assertion`, `MD5Hex Assertion`, `HTML Assertion`, `XPath Assertion`,
  `XPath2 Assertion`, `XML Schema Assertion`, `JSR223 Assertion`, `Compare Assertion`,
  `SMIME Assertion`, `JSON Assertion`, `JSON JMESPath Assertion`) evaluate a single `SampleResult`.
  None asserts a run-wide percentile, error share, request rate, or aggregate count.
- **Taurus PassFail `1.17.3`** (`site/dat/docs/PassFail.md`): evaluates aggregate KPIs (`avg-rt`,
  `stdev-rt`, `p...`, `hits`, `bytes`, `succ`, `fail`, `rc...`) over a JMeter run through Taurus's
  own `passfail` module and criteria grammar (with optional mid-run `stop as failed`). Rendering
  OpenNFR into PassFail makes **Taurus** the target, not Apache JMeter; Taurus requires its own
  separate target description if supported.
- **`abstracta/jmeter-java-dsl` `v2.3`** (`TestPlanStats.java`, `StatsSummary.java`,
  `TimeMetricSummary.java`, `CountMetricSummary.java`, `EmbeddedStatsSummary.java`): executes
  JMeter and aggregates sample statistics in-process into `TestPlanStats`, inspected after the run
  completes. Under Constitution v6.0.0 that is **post-run evaluation** (`EvaluationReport` with
  explicit `spec.evaluator` provenance), not native JMeter assertion rendering.

#### Post-run evaluation paths for JMeter runs

Both paths emit the same `EvaluationReport` (`opennfr.io/v1`) and must declare `spec.evaluator`:

1. **JTL log evaluation (primary):** JMeter writes a JTL (`CSV` or `XML`) log; an external
   post-run evaluator decodes the log, computes aggregates, and emits an `EvaluationReport`
   declaring `name`, `version`, `percentileMethod`, and `relativeError`.
2. **In-process JVM evaluation (`abstracta/jmeter-java-dsl` `TestPlanStats`):** an adapter
   evaluates a `RequirementSet` against `TestPlanStats` after `testPlan(...).run()` and emits an
   `EvaluationReport` declaring `spec.evaluator`.

#### `abstracta/jmeter-java-dsl` `v2.3` (`EmbeddedStatsSummary`) post-run boundaries

| Construct | `TestPlanStats` API | Verdict |
|---|---|---|
| `{}` (whole run) | `overall()` | **can** (post-run) |
| `{loadtest.request.name: "<label>"}` | `byLabel(label)` | **can** (post-run) — flat map keyed by `SampleResult.getSampleLabel()` |
| `{loadtest.request.name: "*"}` | `labels()` | **can** (post-run, caveat) — iterates flat sampler labels; identical sampler labels in different enclosing groups collide |
| `loadtest.group.name: [...]` | — | **cannot** (`unsupported-construct`) — `TestPlanStats` stores flat labels, not an enclosing group hierarchy |
| `loadtest.request.duration` with `min`, `max`, `avg`, `p50`, `p90`, `p95`, `p99` | `sampleTime().min()`, `.max()`, `.mean()`, `.median()`, `.perc90()`, `.perc95()`, `.perc99()` | **can** (post-run) — rounded to whole milliseconds (`Duration.ofMillis(Math.round(...))`); `EmbeddedTimeMetricSummary` uses Apache Commons Math `PSquarePercentile` (P2 heuristic), so `evaluator.percentileMethod` MUST be `unknown` (no guaranteed `relativeError` bound) unless backed by a custom `StatsSummary` or JTL evaluator |
| Arbitrary percentiles (`p99.9`, `p75`, etc.), `stddev`, `sum` on duration | — | **cannot** (`unsupported-construct`) — `TimeMetricSummary` exposes only `min`, `max`, `mean`, `median`, `perc90`, `perc95`, `perc99` |
| `count`, `rate` (total samples) | `samples().total()`, `samples().perSecond()` | **can** (post-run) — `perSecond()` divides by `(endTime - firstTime)` of that `StatsSummary`, not necessarily `TestPlanStats.duration()` |
| `bad: {error.type: "*"}` (`count`, `rate`, fraction) | `errors().total()`, `errors().perSecond()`, ratio over `samples().total()` | **can** (post-run) — derived from `!result.isSuccessful()` only; filtering by specific `error.type` or HTTP status is **cannot** (`unsupported-construct`) |
| `http.client.request.body.size` and `http.client.response.body.size` (`sum`, `rate`) | `sentBytes()` and `receivedBytes()` `.total()`, `.perSecond()` | **can** (post-run, total and rate only) — no per-sample distribution, min/max/avg, or percentiles |

#### `Transaction Controller` group timing (`rel/v5.6.3` vs `jmeter-java-dsl` `v2.3`, checked `2026-12-21`)

Sourced to
[`TransactionController.java`](https://github.com/apache/jmeter/blob/rel/v5.6.3/src/core/src/main/java/org/apache/jmeter/control/TransactionController.java),
[`TransactionSampler.java`](https://github.com/apache/jmeter/blob/rel/v5.6.3/src/core/src/main/java/org/apache/jmeter/control/TransactionSampler.java#L115-L139),
[`SampleResult.java`](https://github.com/apache/jmeter/blob/rel/v5.6.3/src/core/src/main/java/org/apache/jmeter/samplers/SampleResult.java#L637-L650)
(`elapsedTime = endTime - startTime - idleTime`),
[`SampleSaveConfiguration.java`](https://github.com/apache/jmeter/blob/rel/v5.6.3/src/core/src/main/java/org/apache/jmeter/samplers/SampleSaveConfiguration.java)
(`jmeter.save.saveservice.idle_time=true` by default),
[`CSVSaveService.java`](https://github.com/apache/jmeter/blob/rel/v5.6.3/src/core/src/main/java/org/apache/jmeter/save/CSVSaveService.java),
[`SampleResultConverter.java`](https://github.com/apache/jmeter/blob/rel/v5.6.3/src/core/src/main/java/org/apache/jmeter/save/converters/SampleResultConverter.java#L236-L244),
and [`component_reference.xml`](https://github.com/apache/jmeter/blob/rel/v5.6.3/xdocs/usermanual/component_reference.xml)
in `apache/jmeter` `rel/v5.6.3`, plus
[`DslTransactionController.java`](https://github.com/abstracta/jmeter-java-dsl/blob/v2.3/jmeter-java-dsl/src/main/java/us/abstracta/jmeter/javadsl/core/controllers/DslTransactionController.java)
in `abstracta/jmeter-java-dsl` `v2.3`:

- **Additional-sample mode (`generateParentSample=false`, default):** `TransactionController` calls
  `res.sampleEnd()` when the controller exits. With `includeTimers=false` (default since JMeter
  2.11 and in `DslTransactionController`), `elapsed` records the cumulated duration of nested
  samplers (`loadtest.group.cumulated_duration`) and `IdleTime` records accumulated waiting and
  pre/post-processor time, so `elapsed + IdleTime` reconstructs wall-clock `loadtest.group.duration`
  when `saveIdleTime=true` (enabled by default). With `includeTimers=true`
  (`.includeTimersAndProcessorsTime()`), `elapsed` records wall-clock `loadtest.group.duration`
  directly and controller pauses are not added to `IdleTime` (`loadtest.group.cumulated_duration` is
  not recoverable from that CSV row alone).
- **Parent-sample mode (`generateParentSample=true`):** with `includeTimers=false`,
  `TransactionSampler.setTransactionDone()` records `end` at controller exit, sets
  `IdleTime = end - startTime - totalTime`, and `elapsed = totalTime`
  (`loadtest.group.cumulated_duration`), so `elapsed + IdleTime` equals wall-clock when
  `saveIdleTime=true`. With **`includeTimers=true`**, `setTransactionDone()` skips `setEndTime(end)`;
  `SampleResult.addSubResult()` extends parent `endTime` only to the latest child sampler's end, so
  any trailing timer or post-processor after the last child sampler is omitted from `elapsed` (with
  controller pauses not added to `IdleTime`).
- **CSV vs XML JTL:** parent mode omits child samples in CSV (and a row with `IdleTime=0` cannot
  distinguish `includeTimers=true` from `includeTimers=false` with zero pauses without the `.jmx`),
  whereas XML JTL preserves nested `<sample>` subresults only when `saveSubresults=true`
  (`SampleResultConverter.saveSubResults`), enabling post-run sum recovery when each operation is
  counted once (nested `Transaction Controller` elements in parent mode are not properly supported).
- **`jmeter-java-dsl` `TestPlanStats`:** exposes only flat sampler labels and `SampleResult.getTime()`
  without group hierarchy or `IdleTime`, so `loadtest.group.name: [...]` remains **cannot**
  (`unsupported-construct`) there.

## EvaluationReport

`EvaluationReport` (`kind: EvaluationReport`, schema
[`schema/opennfr.io/v1/evaluationreport.schema.json`](schema/opennfr.io/v1/evaluationreport.schema.json))
records the result of post-run evaluation of decoded run measurements against a `RequirementSet`.
A full worked example lives at
[`examples/nightly-soak-report.yaml`](examples/nightly-soak-report.yaml).

### Envelope and `spec`

- `apiVersion: opennfr.io/v1`, `kind: EvaluationReport`, `metadata` (`name`, optional `displayName`,
  optional `annotations`).
- `spec.requirementSet.name` — identifier of the evaluated `RequirementSet`.
- `spec.run.attributes` (optional) — open map of primitive OpenTelemetry semantic convention
  attributes (`string`, `number`, or `boolean`) identifying the evaluated run.
- `spec.evaluator` (required) — provenance of the computed statistics.
- `spec.outcome` — aggregate outcome across `spec.requirements`.
- `spec.requirements` — non-empty list with one result entry per requirement in the source
  `RequirementSet`.

### Recommended OpenTelemetry run-identity attributes

`spec.run.attributes` stays open so new or evolving OpenTelemetry attributes never require a schema
change. The four recommended attributes were checked against `opentelemetry.io` on `2026-12-21`:

| Attribute | OTel semconv status | Meaning |
|---|---|---|
| `service.name` | Stable | Logical name of the service under test |
| `deployment.environment.name` | Stable | Deployment environment (for example `staging`, `production`) |
| `cicd.pipeline.run.id` | Release Candidate | Unique identifier of the CI/CD pipeline run |
| `test.suite.name` | Development | Human-readable name of the test suite |

### `spec.evaluator`

Estimated percentiles differ between histogram and sketch implementations, so every report declares
which implementation produced its statistics:

| Field | Required | Meaning |
|---|---|---|
| `name` | Yes | Evaluator implementation or library (non-empty string) |
| `version` | Yes | Evaluator version (non-empty string) |
| `percentileMethod` | No | Closed enum: `exact`, `hdrhistogram`, `t-digest`, `fixed-buckets`, `unknown` |
| `relativeError` | No | Upper bound on relative estimation error in `[0, 1]` (`0` for exact) |

### Outcomes, reasons, and roll-up

Every level (`paths[]`, predicate, requirement, and `spec.outcome`) uses the canonical
three-outcome vocabulary: `pass`, `fail`, `not-assertable`.

- **Roll-up precedence:** `fail > not-assertable > pass`.
- **Violated guard rule:** when any `guard` has `outcome: fail` (`reason: threshold-not-met`),
  every criterion (and every entry in its `paths[]`) and the requirement itself carry
  `outcome: not-assertable` with `reason: guard-violated`. Green latency measured below target
  load is never reported as `pass`.
- **Not-assertable guard rule:** when a `guard` is `not-assertable` and none failed, no criterion
  or `paths[]` entry may report `pass`, and the requirement rolls up to `fail` if a criterion
  failed, otherwise `not-assertable`.
- **`reason` is forbidden on `pass`**, required on `fail` and `not-assertable` predicates and
  paths, and optional on `fail` and `not-assertable` requirements:

| `reason` | Allowed `outcome` | Meaning |
|---|---|---|
| `threshold-not-met` | `fail` | Measured value violated `op` + `threshold` |
| `guard-violated` | `not-assertable` | A `guard` of the requirement failed, so criteria cannot judge the system |
| `path-not-found` | `not-assertable` | The selected request or group position did not appear in the run |
| `no-data` | `not-assertable` | No samples (or zero denominator) were available to compute the statistic |
| `unsupported-construct` | `not-assertable` | The evaluator or target does not support the predicate construct |

### Per-path results (`paths[]`)

A predicate evaluated over a quantified selector (such as `{loadtest.request.name: "*"}`) carries
`paths[]` instead of a scalar `actualValue` (the two fields are mutually exclusive). Each item
records `path` (ordered list of recorded group names outermost first, followed by the request name
when present), `actualValue` (required on `pass` and `fail`), `outcome`, and `reason`.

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

## What is not in the format yet

Real needs, deliberately absent. Each would add either a dependency the format cannot honour or a
knob before anyone has asked for one. Each is argued under `ideas/`, which this page does not link
into.

| Idea | Why not |
|---|---|
| `window` — measure only the steady phase | Rests on a `loadtest.phase` attribute that nothing emits |
| `baseline` + `tolerance` — "no worse than last time" | Needs stored history of previous runs, which no load generator provides |
| `severity` and `gate` — which violations fail the run | A knob. Today any failed criterion fails the run |
| `defaults` — shared settings written once | Sugar. It buys brevity and costs merge semantics |
| A target description | Arrives with the first tool that needs it |

The load profile — stages, arrival rate, duration — is not a "yet". The tools do not agree on what
an open or a closed model does under degradation, so borrowing the construct would import the
disagreement. The word `workload` is reserved and unused for exactly that.

## What is unresolved

- **Declaring "an error occurred" across tools.** k6 signals it with a separate metric, JMeter with
  a boolean column, Gatling with KO. Expressing that declaratively, without reinventing a rules DSL,
  is unsolved.
- **`good` cannot be written.** § `selector` says why; whether the format should gain a way to state an attribute's absence is open.
- **Percentiles come from histogram buckets**, so two targets asserting one criterion need not
  produce the same number. Whether the format must say anything about resolution is open.
- **Nothing renders.** Until a document becomes some tool's own assertions, tool-agnosticism is
  untested rather than true.

---

| | |
|---|---|
| [GLOSSARY.md](GLOSSARY.md) | the terms, each with the alternative that was rejected |
| [CONTRIBUTING.md](CONTRIBUTING.md) | how to propose a change |
| [`examples/`](examples/) | validated documents |
| `ideas/` | ideas — constructs the format does not have |

## License

[Apache License 2.0](LICENSE)
