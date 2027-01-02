# Glossary

The terms the format carries. Every one appears in
[`schema/opennfr.io/v1/requirementset.schema.json`](schema/opennfr.io/v1/requirementset.schema.json),
[`schema/opennfr.io/v1/evaluationreport.schema.json`](schema/opennfr.io/v1/evaluationreport.schema.json),
or in the gate that validates against them.

What each term *does* is in [the documentation](docs/index.md). This page says what it **means** and what it
displaced — the *Rejected* line is the durable part, because it outlives the term it protects.

Words for constructs the format does not have are in `ideas/`, not here.

---

### RequirementSet

The root document, `kind: RequirementSet`. An envelope — `apiVersion`, `kind`, `metadata` — over
`spec.requirements`, a non-empty list, and optionally `spec.guards`, the run guards.

*Rejected*: `Suite` — carries a testing connotation, and requirements outlive tests. `Policy` —
pulls towards OPA/Rego. `Profile` — will be wanted later for environments.

### Requirement

One human statement about one set of requests. Carries `selector` once, then everything that must
be true of those requests. Never checked on its own; its predicates are.

*Rejected*: `Objective` — taken by OpenSLO for a target with an error budget, which this format
does not have. `NFR` — an acronym is unreadable as a field name.

### Criterion

One machine-checkable statement about the selected requests. A violated criterion means the system
did not meet the requirement.

*Rejected*: `Assertion` — that is a target's own generated artifact, and the moment the word enters
the document the format is nailed to one tool's semantics. `Threshold` — the number inside a
criterion, not the statement. `Check` — too generic, and wanted for the act of checking.

### Guard

Structurally identical to a criterion, different in what a violation means. A criterion states a
property of the **system**; a guard states a condition of the **run** that the criterion assumes.
A test that was meant to push 200 rps, pushed 5, and shows a beautiful p95 has green criteria and
measured nothing.

The format defines no fourth `inconclusive` outcome for a violated guard. In post-run evaluation
(`EvaluationReport`), a violated guard itself carries `outcome: fail` with
`reason: threshold-not-met`, while the requirement's criteria and the requirement itself carry
`outcome: not-assertable` with `reason: guard-violated`: green latency measured under an
invalid load regime is never recorded as `pass`, and the system under test is not blamed for a
generator or environment shortfall.

A guard is written in one of two places. Under a requirement it binds that requirement's `selector`,
like its criteria. On `spec` it is a **run guard**: a condition of the whole run that every
requirement of the document assumes, stated once over all requests whatever a requirement selects,
so it is neither narrowed nor quantified. It is a guard of each requirement, and a report lists it
there with one and the same result.

*Rejected*: a `selector` of its own on a guard — the selection is written once per requirement, and a
condition of the run would be written again in every requirement that assumes it. A requirement
holding only guards — nothing then says which criteria assumed them, and the requirement would
report a verdict about nothing. A criterion invented to carry a guard — a statement about the system
that nobody meant. Run guards under a key of their own in `EvaluationReport` — no evaluator produces
one, and the guard list of a requirement already says which criteria it took down.

*Rejected*: `precondition` — verbose. `context` / `given` — fail to convey that this is a checkable
statement rather than metadata. `workload` — reserved, see below. `inconclusive` as its outcome —
struck in constitution 2.0.0 and kept out in 6.0.0 in favour of the three-outcome vocabulary
(`pass`, `fail`, `not-assertable`).

### selector

Selects the requests, or the group traversals, that a statement is about: a map of attribute name to
value, written once per requirement. `{}` is every request, said explicitly.
`loadtest.group.name` is the ordered list of the groups around a request, outermost first, and `"*"`
is presence rather than a pattern. The rules, with worked examples, are in
[`RequirementSet` Reference § selector](docs/reference/requirement-set.md#selector).

*Rejected*: a **scalar** `loadtest.group.name` — what this entry carried until #53. It stopped at
one group, so a request nested deeper was unwritable, and the spelling reached for instead,
`"Checkout / Payment"`, denotes a group whose recorded name is those eighteen characters. A separate
`loadtest.group.path` key beside it — two keys for one attribute, which Principle II forbids as a
second spelling; the name was never what was missing, the arity was. A scalar-or-array **union**
keeping the old spelling at depth one — two spellings of one hierarchy, and every row that renders
would then have to say which it meant. `loadtest.group.name: []` for "no enclosing group" — a third
spelling of what omitting the key already says, and one that reads as "unconstrained" to whoever
meets it first. `filter` (Keptn) — too generic. `tags` — k6 terminology. `scope` — already means
visibility. Holding the selection per criterion — reads fine for one criterion and duplicates for
every requirement with more than one thing to say. Quantifying over each **distinct attribute value** — what #55 and #56 wrote, retracted by #70: it
counts names while the run counts positions, so one name recorded under two hierarchies was one
statement here and two assertions there, and a document could pass on a pooled number while one of
its positions failed. Quantifying over each **occurrence** — a third granularity, and one no target
has: a position observed a thousand times yields one assertion. Reading `"*"` as presence alone,
pooled the way
`{}` is — what this entry said until #55 and #56: it settled that the attribute must be there and
left the quantifier unstated, so the only honest reading of `{loadtest.request.name: "*"}` was one
`{}` already had, and the value was a longer spelling of something else. "The average endpoint is
fast" and "no endpoint is slow" are different requirements; the format now writes both. Reading a
`"*"` **element** literally, as a group whose recorded name is `*` — what this entry said until
#77. It gave one valid document two published meanings, and it makes the token's meaning depend on
arity: presence in a scalar value, a literal name in a list element, with one selector able to
carry both at once. The argument for it is recorded because it is the strongest one and is what
would revive the reading: an element of a list is not a value of the attribute. What the reading
kept costs is stated where it falls — a group whose recorded name is literally `*` is unnameable,
as a request of that name already is. A spelling for **a request inside a group, at any depth**,
which `["*"]` is not, being exactly one level: no surveyed target asserts over the requests inside
any group. Gatling `<= 3.16` has no such scope, and `forEachGroup` of Gatling `3.17.0` states its
condition of each group itself, checked 2026-12-30. `{loadtest.request.name: "*"}` reaches every
request at any depth, grouped or not. What would reverse it: a surveyed target with a scope over
the requests inside any group.

### metric

The name of what to measure of the selected requests. Borrowed from OpenTelemetry wherever an
equivalent exists, and **equivalent means the quantity, not the string**: where a convention's name
would import a producer this format is not, a name of our own under `loadtest.*` is required rather
than merely permitted. The schema does not enumerate metric names and never will — enumerating them
would make every new metric a change to the format.

*Rejected*: an `indicator` object holding the metric and its own selection — it forced a
requirement about one endpoint being fast *and* reliable to become two requirements with the same
selector written twice. A name for **a span an author bracketed** — a business transaction across
several requests, which no semantic convention names. Declined in v0.6.0 rather than minted: a name
of our own is permitted only under `loadtest.*` and only where semconv has none, and a `loadtest.*`
name nothing emits is a vocabulary of one. The bar it did not clear is the durable part — **a name is minted only where something
outside this repository already records the quantity under one**, and one target's feature is never
sufficient grounds. A name for **what a group scope measures**, a cumulated response time, declined
in v0.6.0 for the same reason and for a second one — that it would not make the shape renderable,
because no scope denotes the requests a path encloses.

**Only the second of those declines was reversed in v0.8.0, and its second reason was simply wrong;
the first — a name for a span an author bracketed — was narrowed rather than reversed.** Where a
target records the span as a group, two distinct quantities exist and the format now keeps them
apart under two names: `loadtest.group.duration` (wall-clock from entry to exit, including pauses
and timers) and `loadtest.group.cumulated_duration` (the sum of the durations of the enclosed
operations, excluding pauses and timers). A bracketed span that no target records as a group still
has no name in the format (see [Units and Names](docs/reference/units-and-names.md) and [Vocabulary, vantage point, and target boundaries](docs/explanation/vocabulary-and-vantage.md)). The minting bar — that a name is minted only
where something outside this repository already records the quantity under one — stands and is now
cleared across multiple dated primary sources (Gatling `3.13.5` / `3.15.1` / `3.17.0`, Grafana k6
`v2.4.0`, and Apache JMeter `rel/v5.6.3`), each named, sourced, and dated in [Units and Names](docs/reference/units-and-names.md),
[Gatling](docs/reference/gatling.md), and [JMeter](docs/reference/jmeter.md). See § *loadtest.request.duration*,
§ *loadtest.group.duration*, and § *loadtest.group.cumulated_duration*.

### loadtest.request.duration

The duration of one recorded operation, measured by the load generator's own clock. The protocol is
an attribute of the operation, not part of the measurement: a generator does not measure "an HTTP
request duration" as a quantity distinct from "a Kafka operation duration" — it measures the elapsed
time of one thing it recorded. The unit under it is the addressable one, and `loadtest.request.name`
is what selects it.

*Rejected*: `http.client.request.duration`, which this replaces. It welds three independent things
into one string — the vantage, the protocol and the granularity — and only the first is fixed by a
load generator. Worse, it is published today by production instrumentation and by any OpenTelemetry
HTTP client, where `client` means the instrumented calling service and not the generator. A
requirement document and a production dashboard could carry one string for two measurements, with
nothing in either to tell them apart — which is the substitution § *metric* and [Vocabulary, vantage point, and target boundaries](docs/explanation/vocabulary-and-vantage.md)
exist to forbid. `loadtest.*` has no such ambiguity by construction: the prefix **is** the vantage
statement.

*Rejected*: `loadtest.operation.duration`. `operation` would be a second word for what
`loadtest.request.name` already addresses, and the format would carry two vocabularies for one
concept. One word with a faint protocol flavour, used consistently, is the cheaper wart.

### loadtest.group.duration

The wall-clock duration of one traversal of a group, from entry to exit, **including pauses and
timers** (for example, Gatling `3.17.0` `slo.group(...).duration`, Grafana k6 `v2.4.0`
`group_duration`, and Apache JMeter `rel/v5.6.3` `Transaction Controller` `elapsed + IdleTime`
under default `includeTimers=false` with `saveIdleTime=true`, or `elapsed` in additional-sample
mode `generateParentSample=false` under `includeTimers=true`).

*Rejected*: overloading `loadtest.group.duration` to mean either wall-clock or the cumulated sum
depending on the target (what `v0.8.0` did). A single requirement document then denoted two
different physical quantities across tools and evaluators. Resolved by separating
`loadtest.group.cumulated_duration`.

*Rejected*: retiring `loadtest.group.duration` in favour of `loadtest.group.wall_duration`. That
broke direct alignment with `loadtest.request.duration`, Gatling `3.17.0` `duration()`, and k6
`group_duration`. Keeping `loadtest.group.duration` for wall-clock is a clean pre-1.0 cut with no
aliases (Principle II); target reach tables for Gatling `<= 3.16` assertions loudly refuse it as
**cannot**.

*Rejected*: `aggregation: sum` over `loadtest.request.duration`. The quantity is a percentile
across traversals of a per-traversal timing — two nested aggregations, and `aggregation` states
one. It is a distinct measured quantity, so it takes a distinct name.

### loadtest.group.cumulated_duration

The **cumulated duration** of the operations enclosed by one traversal of a group, **excluding
pauses, think time, and timers** (for example, Gatling `<= 3.16` `groupCumulatedResponseTime`,
Gatling `3.17.0` `slo.group(...).activeTime`, and Apache JMeter `rel/v5.6.3` `Transaction Controller`
`elapsed` under default `includeTimers=false`). Tools differ on concurrent enclosed operations:
summing independent concurrent operations can exceed wall-clock `loadtest.group.duration`, whereas
Gatling records a concurrent HTTP `.resources(...)` batch as one elapsed interval rather than
summing each overlapping resource (see [Gatling](docs/reference/gatling.md#metrics)).

*Rejected*: `loadtest.group.active_time`. It matches Gatling `3.17.0`'s `activeTime` DSL method,
but departs from the `*.duration` suffix shared by `loadtest.request.duration` and
`loadtest.group.duration`, and implies deduplicated active wall-clock time when concurrent
operations can make the sum exceed `loadtest.group.duration`.

*Rejected*: `loadtest.group.active_duration`. Left unused so it remains unambiguous if a tool ever
measures deduplicated concurrent active wall-clock time.

*Rejected*: keeping `loadtest.group.duration` for the cumulated sum and minting a separate name for
wall-clock. That collides directly with Gatling `3.17.0` `slo.group(...).duration` and k6
`group_duration`, both of which include pauses.

*Rejected*: `aggregation: sum` over `loadtest.request.duration`. The quantity is a percentile
across traversals of a sum across the operations each traversal encloses — two nested aggregations,
and `aggregation` states one. It is a distinct measured quantity, so it takes a distinct name.

### bad / good

Makes a predicate a fraction of the selected requests rather than a measurement of something they
carry. Both narrow the requirement's selection: the numerator is the selected requests that also
match, the denominator is the requirement's own selection, so the denominator is never written
twice. At most one of the two appears. A numerator says what happened to a request, never which
request it is, so it names neither a request nor a group: which requests is the job of the
requirement's `selector`.

*Rejected*: an `error_rate` metric — a derived quantity is not a metric, and a second vocabulary is
a second source of truth. `total` as an explicit denominator — it is the requirement's selection by
construction, and writing it twice invites the two to disagree. **Naming a request or a group inside
a numerator** — a request named there without its group, under a requirement about grouped
requests, leaves the numerator empty whatever the run did, so the predicate passes and has checked
nothing; so does a name that disagrees with the requirement's own. JSON Schema cannot compare the
two selectors, and no surveyed target renders such a numerator. **Reading the group rule differently
inside a numerator** — one map would then have two readings, and a disagreeing name would still
leave the numerator empty.

### aggregation

The statistic that reduces many numbers to one. `rate` reads from the shape it is applied to, and a
predicate has three: over the requests themselves it is per second, over a fraction it is the share,
over a `metric` it is that metric's observations per second.

*Rejected*: `mean` — `avg` is the spelling in every format surveyed. A separate `throughput`
statistic — it is `rate`, and OpenTelemetry has no throughput metric either, for the same reason.
Making `count` and `rate` beside a `metric` **invalid in the schema** — proposed by #57 as the way
to remove the ambiguity at its source, and rejected in v0.6.0: the shape denotes how many
observations of the metric the selection carries, which is not how many requests it carries wherever
the metric is not recorded for every request, and narrowing the schema to a target's reach is what
the constitution's Principle IX forbids. It would also have put this shape on the far side of a
line the format draws everywhere else: `sum`, `neq` and `http.route` are refused by the reach tables
and valid in the schema, and no principle distinguishes this one from them.
What would reverse it: no surveyed target computing a per-metric observation count, checked against
dated documentation.
Declaring the `metric` **ignored** where the aggregation does not read it — #57's other option, and
the one Principle III forbids by name: an ignored key is a document saying something the run does not
check.

### op

The comparison.

*Rejected*: symbols (`<`, `<=`) — they validate poorly, need string parsing, and half of them need
escaping somewhere on the way.

### threshold and unit

`threshold` is a number, always — no decimal strings, no embedded unit. `unit` is mandatory and
drawn from a closed enumeration. A mandatory unit settles "is 0.1 a fraction or a percentage?",
which OpenSLO answers with two fields and this format answers with one. Where a predicate carries no
`metric`, its shape fixes the unit: a share is `%` or `1`; a count of requests is `{request}` and
their rate `{request}/s`; a count of group traversals is `{iteration}` and their rate
`{iteration}/s`, one iteration being one traversal of the selected group. A count of a fraction of
traversals may also be written `{request}`: that is the only spelling `gatling-picatinny` 1.31.0
reads for it (checked `2026-12-30`), and a released renderer that reads `{iteration}` there is what would retire it. With a
`metric` the unit is the metric's, which the schema does not know.

*Rejected*: a `{traversal}` unit for group traversals — a second word for what `{iteration}`
already denotes, with no producer that tells them apart. `{request}` for a count of traversals — a
traversal is not a request, and a reader would compare the two numbers; it stays only for a count of
a fraction, where documents already carry it. Full UCUM — a grammar parser
for seventeen units is the string-DSL mistake in a different hat. `threshold: "500ms"` — that is
string parsing. A **precision bound on `threshold`**
(`multipleOf`, or a stated significant-digit limit) — proposed as the way to settle whether a
converted threshold is a whole number, and refused on two independent grounds. It narrows the
schema to one target's reach, which § *aggregation* already refused in these words when #57
proposed it for `count` and `rate`; and it does not work, because JSON Schema 2020-12 says only
that "division by this keyword's value results in an integer" and prescribes no arithmetic for it,
so an implementation is free to do that division in binary floating point. `multipleOf: 0.001`
rejects `1.001`, `1.003` and `1.005` under `jsonschema` **4.26.0**, **checked 2026-09-01**: the
very values the bound was proposed to admit. What settles the question instead is an arithmetic, stated
in [Gatling](docs/reference/gatling.md#threshold-conversion-and-range-rules): the conversion is exact decimal arithmetic on
the value the threshold denotes.
What would reverse it: a JSON Schema numeric constraint defined over decimal values rather than
binary floats, and a reason to bound the format that does not come from one target's target type.

### displayName

Free human text beside the machine identifier. Inert: nothing selected, measured or compared
depends on it, and two documents differing only in their display names say the same thing.

*Rejected*: `label` — in JMeter a *label* is the sampler name, so the word already means an address
here. `title` — collides with JSON Schema's own. `description` — invites paragraphs where a phrase
is wanted.

### name

The machine identifier: lowercase letters, digits and hyphens. Restricted for two reasons this
repository can check. An identity is compared for **equality** — `scripts/verify.sh` decides
uniqueness by comparing one to another — so a closed character set is what makes two identities
that look alike to a reader be alike to the check; `Peak` and `peak ` would otherwise read as one
collision and compare as two. And `$defs/name` is a single spelling rule shared by `metadata.name`,
a requirement's `name` and a predicate's `name`, so a reader learns it once and applies it in three
places.

*Rejected*: free-form strings — two identities differing only in case or trailing space would read
as one and compare as two, and a document a reader calls ambiguous would pass the uniqueness check.
Indices (`criterion: 0`) — they break whenever the file is edited.

### predicateId

The identity of a predicate: its `name` if set, otherwise its `aggregation`. What it must be unique
within is stated in [`RequirementSet` Reference](docs/reference/requirement-set.md#predicate-identity-predicateid); JSON Schema cannot express that
fallback, so the gate checks it.

*Rejected*: `criterionId`, which this term replaces — it named the identity of a predicate after one
of the two lists that hold predicates, and `criteria` and `guards` hold the same shape. The mismatch
became load-bearing rather than untidy when uniqueness was scoped to the list: a guard carries an
identity on the same terms a criterion does, and the gate's own failure message said `criterionId`
of a guard. *Rejected*: `identity` — it collides with [Gatling](docs/reference/gatling.md#identity)'s Identity axis, which is about
what a target does with the key, not what the key is.

*Rejected*: requiring `name` on every predicate — a name is noise where `p99` and `max` already
distinguish two statements. *Rejected*: scoping uniqueness to the whole requirement rather than to
one list. A guard and a criterion are statements about different things — whether the run happened,
and whether the system held — and a report separates them for that reason, so two `rate` predicates
one on each side are never mistaken for one statement. Inside a single list there is no such
separation, which is why the rule bites there and only there. A report lists a run guard among the
guards of each requirement, so those two places make one list. The wider scope would force a name on
the guard/criterion pair alone, buying nothing the split has already bought.

### annotations

A map of string to string on `metadata`, and the format's only extension point. The `opennfr.io/`
prefix is reserved.

*Rejected*: arbitrary extra fields anywhere — an unknown field is a typo far more often than an
extension, and treating it as an extension is how a misspelled `agregation:` turns a run green.

### EvaluationReport

The result document, `kind: EvaluationReport`. An envelope — `apiVersion`, `kind`, `metadata` —
over `spec`: the source `requirementSet` reference, optional `run.attributes` (OpenTelemetry
semantic convention attributes), required `evaluator` provenance, the aggregate `outcome`, and
one result entry per requirement in the source `RequirementSet`.

*Rejected*: `TestReport` — ties the result to a test runner rather than to a `RequirementSet`.
`ResultSet` — vague and invites confusion with SQL result sets. `AssertionReport` — ties post-run
evaluation back to one load generator's native assertion artifact.

### outcome

The canonical three-state verdict vocabulary used at every level of an `EvaluationReport`
(`paths[]`, predicate, requirement, and `spec.outcome`):

- `pass` — the evaluated condition held and its applicability guards held;
- `fail` — a threshold was violated (`threshold-not-met`);
- `not-assertable` — the condition could not be asserted against the system (a violated or
  unassertable guard, a missing path, absent data, or an unsupported construct).

Roll-up precedence is `fail > not-assertable > pass`. When a `guard` fails, it carries
`outcome: fail` (`reason: threshold-not-met`) while every criterion (and every entry in its
`paths[]`) and the requirement itself carry `outcome: not-assertable` (`reason: guard-violated`).
When a `guard` is `not-assertable` and none failed, no criterion or `paths[]` entry may carry
`pass`, and the requirement rolls up to `fail` if a criterion failed or `not-assertable`
otherwise.

*Rejected*: `warn` — introduces a scoring policy before a concrete need exists. `noData` and
`skipped` — split what is operationally one outcome (`not-assertable`) and cause tools to disagree
on naming; the cause lives in `reason` instead. `inconclusive` — struck in constitution 2.0.0.
`error` / `unknown` — overlap with `not-assertable` without defining distinct consumer behavior.

### reason

A closed enumeration explaining why an outcome is `fail` or `not-assertable`:

- `threshold-not-met` — required on `fail` predicates and paths (and the only allowed reason on a
  `fail` requirement);
- `guard-violated`, `path-not-found`, `no-data`, `unsupported-construct` — allowed on
  `not-assertable` outcomes.

Forbidden when `outcome` is `pass`.

*Rejected*: free-form string messages as the primary discriminator — two producers cannot match on
prose. `threshold-exceeded` — wrong direction for `gte`, `gt`, `eq`, and `neq` predicates.

### evaluator

Provenance block on `EvaluationReport.spec` naming the implementation that computed the statistics:
required `name` and `version`, optional `percentileMethod` (closed enum: `exact`, `hdrhistogram`,
`t-digest`, `fixed-buckets`, `unknown`), and optional `relativeError` (in `[0, 1]`).

*Rejected*: omitting provenance — estimated percentiles are not portable across implementations,
so two evaluators can report different numbers for identical traffic. Free-form `percentileMethod`
strings — drift across tools.

### actualValue

The numeric measurement reported for a predicate or a single `paths[]` entry in the predicate's
`unit`. Required when `outcome` is `pass` or `fail` (unless a predicate carries `paths[]` instead
of a scalar value). Mutually exclusive with `paths` on `predicateResult`.

*Rejected*: `measured` — a second name for the same quantity alongside `actualValue` would violate
Principle II (no aliases). `value` — ambiguous beside `threshold`. `observed` — drifts from
`actualValue`.

### paths

Per-position breakdown array on a `predicateResult` for quantified selectors (such as
`{loadtest.request.name: "*"}`). Each entry records `path` (non-empty ordered list of recorded
group names outermost first, followed by the request name when present), optional `actualValue`
(required on `pass` and `fail`), `outcome`, and `reason`. Mutually exclusive with scalar
`actualValue` on `predicateResult`.

*Rejected*: delimiter-joined path strings (for example `"Checkout / POST /checkout"`) — breaks
whenever a recorded group or request name contains the delimiter.

---

### conformance case

A document, or a pair of a set and a report, that every implementation of the format judges alike. It sits in
`conformance/` under `valid/` or `invalid/`; an invalid one names the code and the place of each problem.

*Rejected*: `fixture` — names what a test uses, not what an implementation owes. `example` — `examples/` shows
how to write a document, and a conformance case is often written to be refused.

---

## Reserved

### workload

**Reserved; unused.** If an executable load profile — stages, arrival rate, duration — is ever
added, that is what it must be called. This is why a requirement's applicability conditions are
`guards` and not `workload`: so the name is not consumed by the wrong meaning first.

A throughput requirement ("sustains at least 200 rps") is an ordinary requirement with
`aggregation: rate`, and needs no special mechanism. Not to be confused with a load profile.
