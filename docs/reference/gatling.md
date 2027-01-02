# Gatling Target Reference

This page is the single canonical target description for **Gatling** (`<= 3.16` assertion DSL, plus a dated note on Gatling `3.17.0` SLOs).

**Primary sources:**

- Gatling `v3.15.1` (`AssertionSupport.scala`, `AssertionBuilders.scala`, `AssertionPathParts.scala`, `AssertionModel.scala`), checked `2026-08-20` and re-checked `2026-08-24` for assertion scopes (`Global`, `ForAll`, `Details(parts)`).
- `LogFileData.findPathByParts`, checked `2026-08-25` at `v3.15.1` and `v3.13.5`.
- `io.gatling.shared.model.assertion.AssertionStatsRepository` and `io.gatling.commons.stats.assertion.Assertion`, read with `javap` from `gatling-shared-model` `0.0.11` and `gatling-charts` `3.13.5`, checked `2026-08-31` (`Assertion` byte-identical in `3.11.5`).
- `AssertionBuilders.scala` (`gatling-core` `3.13.5`), `Assertion$WithPathAndTimeMetric` (`gatling-core-java` `3.13.5`), `Condition$Lt` / `Condition$Between` (`gatling-shared-model_2.13` `0.0.11`), checked `2026-09-01`.
- Gatling `v3.16.0` `AssertionBuilders.scala` ([lines 22–42](https://github.com/gatling/gatling/blob/v3.16.0/gatling-core/src/main/scala/io/gatling/core/assertion/AssertionBuilders.scala#L22-L42)) and `ResourceAggregator.scala` ([v3.16.0](https://github.com/gatling/gatling/blob/v3.16.0/gatling-http/src/main/scala/io/gatling/http/fetch/ResourceAggregator.scala#L177-L190), [v3.17.0](https://github.com/gatling/gatling/blob/v3.17.0/gatling-http/src/main/scala/io/gatling/http/fetch/ResourceAggregator.scala#L178-L188)), `Session.scala` ([v3.17.0](https://github.com/gatling/gatling/blob/v3.17.0/gatling-core/src/main/scala/io/gatling/core/session/Session.scala#L216-L225)), and Gatling `3.17.0` SLOs ([`Slo.scala`](https://github.com/gatling/gatling/blob/v3.17.0/gatling-core/src/main/scala/io/gatling/core/slo/Slo.scala), [`SloCode.scala`](https://github.com/gatling/gatling/blob/v3.17.0/gatling-core/src/main/scala/io/gatling/core/slo/SloCode.scala), [`SloMessages.scala`](https://github.com/gatling/gatling/blob/v3.17.0/gatling-charts/src/main/scala/io/gatling/charts/slo/SloMessages.scala), [`LogFileData.scala`](https://github.com/gatling/gatling/blob/v3.17.0/gatling-charts/src/main/scala/io/gatling/charts/stats/LogFileData.scala)), checked `2026-12-21`.
- `gatling-picatinny` `1.31.0`, `opennfr/Reach.scala` and `opennfr/Model.scala` at `20a62c1`, checked `2026-12-30`: what that renderer of `RequirementSet` documents admits on a group and which keys it reads.

Published `RequirementSet` examples in `examples/` are restricted to predicates that match a **can** row across every axis below. Unlisted rows are rejected for Gatling assertion rendering; the schema itself remains wider.

## Selection

Gatling's assertion scopes are `Global`, `ForAll`, and `Details(parts)` where `parts` is `List[String]` of recorded group and request names. Routes, HTTP methods, status codes, and error types are not addressable as assertion scopes.

| OpenNFR selector | Gatling | Status |
|---|---|---|
| `{}` | `global` | **can** |
| `{loadtest.request.name: X}`, `X` a string other than `"*"` | `details("X")` | **can** — matches the request named `X` with no enclosing group. `X` is a path part, never a pattern |
| `{loadtest.group.name: [G₁, …, Gₙ], loadtest.request.name: X}`, every part a string other than `"*"` | `details("G₁" / … / "Gₙ" / "X")` | **can** — matches request `X` whose exact enclosing hierarchy is `G₁…Gₙ`, at any depth |
| `{loadtest.request.name: "*"}` | `forAll()` | **can** — one statement per recorded request position `(hierarchy, name)`, at any depth. `allRequestPaths()` collects only request keys, discarding groups |
| `{loadtest.group.name: [G₁, …, Gₙ], loadtest.request.name: "*"}` | — | **cannot** — no Gatling scope both quantifies and carries a path |
| `{loadtest.group.name: [..., "*", ...]}`, with or without a request name | — | **cannot** — no Gatling scope carries a wildcard path part |
| `loadtest.group.name` as a string, or `[]` | — | Rejected by the schema before target reach is evaluated |
| `{loadtest.group.name: [G₁, …, Gₙ]}`, no request name, every part a string other than `"*"` | `details("G₁" / … / "Gₙ")` resolving to a group | **can**, paired with `loadtest.group.cumulated_duration`, or as a share or count of `bad: {error.type: "*"}` (`failedRequests`, which on a group counts its failed traversals). Any other metric (`loadtest.group.duration`, `loadtest.request.duration`, etc.) and any other predicate without a `metric` is refused |
| Any path value that is not a string | — | **cannot** — path parts are strings (`{loadtest.request.name: 200}` is not renderable; `{loadtest.request.name: "200"}` is) |
| `{http.route: ...}` | — | **cannot** |
| `{http.request.method: ...}` | — | **cannot** |
| `{http.response.status_code: ...}` | — | **cannot** |
| Any other attribute | — | **cannot** |

### Preconditions and binding behavior

- **Name collision on `details(...)`:** `LogFileData.findPathByParts` performs a `collectFirst` over a `mutable.HashMap` containing both request paths and group paths. A rendered `details(...)` path must not simultaneously match both a recorded request path and a recorded group path; otherwise, which one matches depends on hash order, and a group match reads `groupCumulatedResponseTimeGeneralStats` instead of request response time. `forAll()` does not call `findPathByParts`.
- **Guard quantification:** A requirement's `selector` binds both `criteria` and `guards`. Under `{loadtest.request.name: "*"}`, guards render as `forAll()` assertions per observed request position (and yield zero checks on an empty run). A [run guard](requirement-set.md#run-guards) (`spec.guards`) renders once as a `global` assertion, whatever the requirements select. A violated assertion fails the Gatling run; Gatling does not mark the other assertions as not assertable.
- **Renderer support of run guards:** `gatling-picatinny` 1.31.0 (checked `2026-12-30`) and 1.32.1 (checked `2027-01-02`) do not read `spec.guards`. It ignores the key without an error, so the run passes with the condition unchecked. With those releases, write the condition under a requirement whose `selector` is `{}`, which renders as `global`.

## Metrics

| OpenNFR `metric` | Gatling | Status |
|---|---|---|
| `loadtest.request.duration` | `responseTime` | **can** — under any admitted selector **except** a group-only hierarchy (no `loadtest.request.name`), which resolves to a group |
| `loadtest.group.cumulated_duration` | `groupCumulatedResponseTimeGeneralStats` | **can** (with concurrency caveat) — **only** under `{loadtest.group.name: [G₁, …, Gₙ]}` with no `loadtest.request.name`. Excludes pauses inside a group. Sequential requests sum enclosed durations; a concurrent HTTP `.resources(...)` batch is recorded as **one elapsed interval** rather than summing overlapping resources |
| `loadtest.group.duration` | — | **cannot** in Gatling `<= 3.16` assertions — `LogFileData.groupDurationGeneralStats` is absent from `AssertionStatsRepository`, and `gatling.charting.useGroupDurationMetric` (noted in [opennfr#89](https://github.com/galax-io/opennfr/issues/89)) affects report charts only. In Gatling `3.17.0` SLOs, `slo.group(...).duration` (`SloMeasure.Duration`) is Enterprise-only and yields `SloResult.NotEvaluated` (`N/A`) in OSS without failing the run. `simulation.log` records both wall-clock and accumulated group timings for external post-run evaluators |
| `http.client.request.duration` | — | **cannot** — retired in v0.8.0 and not aliased |
| `http.client.request.body.size`, `http.client.response.body.size` | — | **cannot** — assertion DSL reaches response time and request counts only |
| Any other metric | — | **cannot** — only `loadtest.request.duration` and `loadtest.group.cumulated_duration` have checked Gatling `<= 3.16` assertion renderings |

`gatling-picatinny` 1.32.1 does not refuse `loadtest.group.duration`: it checks the cumulated time of the group's requests instead and logs a warning (checked `2027-01-02`).

### Gatling `3.17.0` SLO API note (checked `2026-12-21`)

In Gatling `3.17.0`, `GroupScope` splits group timing into `activeTime` (`SloMeasure.ActiveTime`, backed by `groupCumulatedResponseTimeGeneralStats`, evaluated in both OSS and Enterprise, corresponding to `loadtest.group.cumulated_duration` with the same concurrent `.resources(...)` behavior) and `duration` (`SloMeasure.Duration`, wall-clock including pauses, Enterprise-only — OSS emits `SloResult.NotEvaluated` / `N/A` without failing the run — corresponding to `loadtest.group.duration`). The capability tables in this document specify the Gatling `<= 3.16` assertion DSL; a separate `3.17+` SLO profile is tracked separately.

## Aggregations

### Over a metric

Applies to `loadtest.request.duration` (and to `loadtest.group.cumulated_duration` under a group-only selector via `details(groupPath).responseTime`, which redirects to `groupCumulatedResponseTimeGeneralStats` internally and returns the same `Stats` shape).

| OpenNFR `aggregation` | Gatling | Status |
|---|---|---|
| Any percentile matching `^p\d{1,2}(\.\d+)?$` | `responseTime.percentile(n)` | **can** — target threshold is `Int` milliseconds (fractional milliseconds cannot be represented) |
| `max`, `min` | `responseTime.max` / `.min` | **can** |
| `avg` | `responseTime.mean` | **can** |
| `stddev` | `responseTime.stdDev` | **can** |
| `sum` | — | **cannot** — `responseTime` exposes no sum |
| `count` | — | **cannot** — metric observation count differs from request count whenever a metric is not recorded on every request |
| `rate` | — | **cannot** — no rate of metric observations exists |

### Over requests themselves (no `metric`, no `bad`/`good`)

| OpenNFR `aggregation` | Gatling | Status |
|---|---|---|
| `count` | `allRequests.count` | **can** |
| `rate` | `requestsPerSec` | **can** (`Double` target) |

### Over a fraction (`bad` or `good`)

| OpenNFR predicate | Gatling | Status |
|---|---|---|
| `rate` with `bad: {error.type: "*"}` | `failedRequests.percent` | **can** — percent in `0..100` |
| `count` with `bad: {error.type: "*"}` | `failedRequests.count` | **can** |
| Any narrower `bad` (for example, status code or specific error type) | — | **cannot** — `failedRequests` counts KO outcomes only |
| `bad: {}` | — | **cannot** |
| `good` in any form | — | **cannot** — `successfulRequests` has no OpenNFR fraction equivalent |
| Percentile of a fraction | — | Rejected by the schema |

## Operators

| OpenNFR `op` | Gatling | Status |
|---|---|---|
| `lt`, `lte`, `gt`, `gte` | `lt`, `lte`, `gt`, `gte` | **can** |
| `eq` | `is` | **can** |
| `neq` | — | **cannot** — Gatling conditions offer no negation or complement over continuous quantities |

## Units

| Gatling statistic | Accepted OpenNFR units | Native unit | Target type |
|---|---|---|---|
| `responseTime.*` | `ns`, `us`, `ms`, `s`, `min`, `h` | milliseconds | `Int` |
| `groupCumulatedResponseTime.*` | `ns`, `us`, `ms`, `s`, `min`, `h` | milliseconds | `Int` |
| `failedRequests.percent` | `%`, `1` | percent (`0..100`) | `Double` |
| `allRequests.count`, `failedRequests.count` | `{request}` | count | `Long` |
| `requestsPerSec` | `{request}/s` | per second | `Double` |
| — | `By`, `KiBy`, `MiBy`, `GiBy`, `{iteration}`, `{iteration}/s`, `{vu}` | — | Not reachable through any assertable statistic |

### Threshold conversion and range rules

- **Exact decimal arithmetic:** Unit conversion uses exact decimal arithmetic on the denoted threshold value, never binary floating-point multiplication (so `1.001 s` converts cleanly to `1001 ms`).
- **Integral target rule:** Where the Gatling DSL target type is integral (`Int` for `responseTime.*` / `groupCumulatedResponseTime.*`, `Long` for `*.count`), the threshold converted to the native unit must be an exact whole number within that type's bounds (`Int` max `2147483647` ms). Values such as `0.5 ms`, `1500 ns`, `20.5` `{request}`, or `2149200 s` (`2149200000 ms` > `Int` max) are unrenderable without rounding and are refused.

## Identity

| OpenNFR field | Gatling | Status |
|---|---|---|
| `name`, and fallback `aggregation` | — | **not carried** — `Assertion` is `(path, target, condition)` with no label field. The predicate renders, and the key does not travel into the assertion |
| `displayName` | — | **not carried** — inert human text |

## Target-wide behavior

- **No mid-run abort:** Gatling evaluates assertions after the run completes.
- **Empty data asymmetry:** `forAll()` (`{loadtest.request.name: "*"}`) expands over observed request paths; if no requests were recorded, it emits zero results and passes. A `details(...)` path that matches nothing fails with a resolution error.
