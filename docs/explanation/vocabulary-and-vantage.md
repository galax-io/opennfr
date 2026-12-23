# About vocabulary, vantage point, and target boundaries

OpenNFR treats vocabulary as its primary compatibility surface. A term is harder to withdraw than a schema property, and two tools using the same string for two different physical measurements create the exact illusion of portability the format exists to prevent.

## Borrowing OpenTelemetry names — and why vantage point forbids false reuse

OpenNFR borrows metric and attribute names from OpenTelemetry semantic conventions whenever an equivalent **quantity** exists, and defines names under `loadtest.*` only where semconv has none. Derived quantities such as `throughput` or `error_rate` never become metrics because they are aggregations (`rate` over requests or over a `bad: {error.type: "*"}` fraction) of existing observations.

Crucially, *equivalent* means the same physical quantity and producer vantage point, not the same string. A load generator measures latency as an external client simulator; a production stack usually measures latency on the server or inside an instrumented calling service. Until v0.8.0, OpenNFR used `http.client.request.duration` for request latency — and then retired it without an alias. Existing production services and OpenTelemetry HTTP clients already emit `http.client.request.duration` to mean an application's outbound HTTP call, and load generators also execute non-HTTP operations (such as Kafka or gRPC). Reusing that string would allow a requirement document and a production dashboard to carry the same metric name for two incompatible measurements.

Minting `loadtest.request.duration` solves this by construction: the `loadtest.*` prefix declares the load-generator vantage point, while protocol details belong in attributes on the operation. By contrast, `http.server.request.duration` remains borrowed verbatim because a requirement using it intentionally targets server-side telemetry rather than the generator's clock.

## Separating `loadtest.group.duration` and `loadtest.group.cumulated_duration`

Multi-step business transactions recorded as groups expose two distinct timings across load generators:

- **`loadtest.group.duration`:** wall-clock duration of one group traversal from entry to exit, **including** pauses, think time, and timers (measured natively by Grafana k6 `v2.4.0` `group_duration` and Gatling `3.17.0` Enterprise `slo.group(...).duration`).
- **`loadtest.group.cumulated_duration`:** cumulated duration of the operations enclosed by one group traversal, **excluding** pauses and timers (measured natively by Gatling `<= 3.16` `groupCumulatedResponseTime` and Gatling `3.17.0` `slo.group(...).activeTime`, and recorded by Apache JMeter `rel/v5.6.3` `Transaction Controller` under default `includeTimers=false`).

Releases `v0.8.0` to `v0.17.0` overloaded `loadtest.group.duration` to mean whichever timing a given target emitted (for Gatling, the cumulated sum). That meant a single unchanged requirement document asserted two different physical quantities depending on which tool executed it. Splitting the two names preserves one meaning per document, while target capability descriptions loudly refuse whichever quantity a target cannot assert. Where a tool does not bracket a span as a group at all, OpenNFR provides no synthetic group metric — writing `loadtest.request.duration` for a multi-request transaction would misstate what was measured.

Since `v0.18.0`, a document written for those releases that means the cumulated sum must say `loadtest.group.cumulated_duration`. The schema does not enumerate metric names, so the old spelling still validates, now with the wall-clock meaning.

## The `loadtest.request.name` portability debt

Addressing an endpoint by `http.route` is portable across tools and correlates directly with production telemetry, but almost no load generator emits `http.route` out of the box. Every generator instead exposes an arbitrary author-chosen label (k6's `name` tag, Gatling's request name, JMeter's sampler label).

OpenNFR therefore uses `loadtest.request.name` and `loadtest.group.name` as an honest fallback. Neither name has been submitted to OpenTelemetry, and no generator emits them under those literal spellings — meaning documents using `loadtest.request.name` depend on tool-specific labels and an unstandardized namespace. That debt is recorded openly rather than hidden behind a claim of universal zero-config portability.

## Why target descriptions are allowlists and why JMeter is post-run only

A requirement document never names a target tool. Instead, each target has a single canonical capability description (such as [Gatling](../reference/gatling.md) and [JMeter](../reference/jmeter.md)) recording which constructs that target can assert, which differences in percentile or batch timing apply, and where the gaps lie.

Experience with Gatling showed that target capability tables must act as **allowlists**, not denylists. An initial denylist-style specification let unrenderable combinations through — such as `bad: {}`, status-code filters inside `bad`, percentiles in `%`, and fractional milliseconds — forcing a hypothetical renderer either to silently approximate another metric or to fail unexpectedly. Every axis now matches explicit **can** rows, and anything unlisted is refused for native assertion rendering while remaining valid in the schema.

For **Apache JMeter** (`rel/v5.6.3`, checked `2026-12-21`), primary source inspection showed that all 15 built-in JMeter assertions evaluate a single `SampleResult` rather than run-wide percentiles, error rates, or request rates. Rendering OpenNFR into Taurus `PassFail` targets Taurus's own engine rather than JMeter, and `abstracta/jmeter-java-dsl` `TestPlanStats` inspects aggregate statistics in-process after a run finishes. OpenNFR therefore classifies JMeter runs under **post-run evaluation** (`EvaluationReport` with explicit `spec.evaluator` provenance) rather than pretending JMeter natively asserts aggregate NFRs.

## Format boundaries and open questions

OpenNFR deliberately leaves several constructs out of the schema — including `window` (steady-phase filtering, blocked on missing `loadtest.phase` emission), `baseline` + `tolerance` (requires stored run history), `severity` / `gate` policies, `defaults` inheritance, and executable `workload` load profiles (where open vs. closed models diverge under degradation). Proposals for these and related ideas are parked in `ideas/ideas.md`, isolated from the specification so they can be evaluated or dropped without breaking valid documents.

Four questions remain open for future work:

- **Uniform error signaling across tools:** k6 reports failures via a metric, JMeter via a boolean `success` column, and Gatling via KO status; expressing that mapping declaratively without inventing a rules DSL remains unsolved.
- **Attribute absence in selectors:** selectors cannot express attribute absence (other than an omitted `loadtest.group.name` beside a concrete request name), which leaves `good` fractions largely unexpressible today.
- **Histogram and sketch divergence:** percentile estimation methods differ across evaluators and targets, and whether the format should constrain resolution beyond `spec.evaluator` provenance remains open.
- **No reference renderer or evaluator yet:** until an implementation in this repository renders a `RequirementSet` or produces an `EvaluationReport`, cross-tool portability is specified by schema and target descriptions rather than demonstrated in executable code.
