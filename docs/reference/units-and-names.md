# Units and Names Reference

## Units

`unit` is a closed enumeration of 17 values (a subset of UCUM), required on every predicate in both [`RequirementSet`](requirement-set.md#predicate) and [`EvaluationReport`](evaluation-report.md#predicateresult).

| Group | Allowed values | Canonical unit |
|---|---|---|
| Time | `ns`, `us`, `ms`, `s`, `min`, `h` | `s` |
| Fraction | `%`, `1` | `1` |
| Data | `By`, `KiBy`, `MiBy`, `GiBy` | `By` |
| Counts | `{request}`, `{request}/s`, `{iteration}`, `{iteration}/s`, `{vu}` | — |

Data units use binary prefixes only (`KiBy`, `MiBy`, `GiBy`). Decimal prefixes (`kB`, `MB`) are absent from the enumeration.

Where a predicate carries no `metric`, its shape fixes the unit and the schema checks it: see the [composition rules](requirement-set.md#predicate-composition-rules). It does not validate the unit of a `metric`. Target capability descriptions (such as [Gatling](gatling.md#units)) specify which units each target statistic accepts.

## Canonical metrics

OpenNFR borrows metric names from OpenTelemetry semantic conventions whenever an equivalent quantity exists, and defines names under `loadtest.*` only where semantic conventions have no equivalent. The schema does not enumerate metric names.

| Metric name | Canonical unit | Role |
|---|---|---|
| `loadtest.request.duration` | `s` | Duration of one recorded operation measured by the load generator's clock; protocol is an attribute of the operation |
| `loadtest.group.duration` | `s` | Wall-clock duration of one traversal of a group, from entry to exit, including pauses and timers |
| `loadtest.group.cumulated_duration` | `s` | Cumulated duration of the operations enclosed by one traversal of a group, excluding pauses and timers |
| `http.client.request.body.size` | `By` | HTTP request body volume sent |
| `http.client.response.body.size` | `By` | HTTP response body volume received |
| `http.server.request.duration` | `s` | Server-side HTTP request duration when a requirement is stated over system telemetry rather than generator measurements |

`http.client.request.duration` is retired (since v0.8.0) and not aliased. See [About vocabulary, vantage point, and target boundaries](../explanation/vocabulary-and-vantage.md) for the rationale behind the vantage-point rule and group duration split.

### Group metric support across surveyed tools

Checked against primary tool documentation and source on `2026-12-21`:

- **`loadtest.group.cumulated_duration`:** natively assertable in Gatling `<= 3.16` assertions (`groupCumulatedResponseTimeGeneralStats`, with the concurrent resource-batch caveat documented in [Gatling](gatling.md#metrics)) and Gatling `3.17.0` SLOs ([`Slo.scala`](https://github.com/gatling/gatling/blob/v3.17.0/gatling-core/src/main/scala/io/gatling/core/slo/Slo.scala), [`SloCode.scala`](https://github.com/gatling/gatling/blob/v3.17.0/gatling-core/src/main/scala/io/gatling/core/slo/SloCode.scala), [`LogFileData.scala`](https://github.com/gatling/gatling/blob/v3.17.0/gatling-charts/src/main/scala/io/gatling/charts/stats/LogFileData.scala), [`SloMessages.scala`](https://github.com/gatling/gatling/blob/v3.17.0/gatling-charts/src/main/scala/io/gatling/charts/slo/SloMessages.scala)). Also recorded (not natively asserted) by Apache JMeter `rel/v5.6.3` `Transaction Controller` under default `includeTimers=false` (see [JMeter](jmeter.md#transaction-controller-group-timing)).
- **`loadtest.group.duration`:** natively assertable in Grafana k6 `v2.4.0` (`group_duration` thresholds emit wall-clock `end.Sub(start)` including `sleep()`: [`metrics/builtin.go`](https://github.com/grafana/k6/blob/v2.4.0/metrics/builtin.go), [`internal/js/modules/k6/k6.go`](https://github.com/grafana/k6/blob/v2.4.0/internal/js/modules/k6/k6.go#L103-L148), [`internal/js/modules/k6/asyncgroup.go`](https://github.com/grafana/k6/blob/v2.4.0/internal/js/modules/k6/asyncgroup.go#L33-L43); no full k6 target table is published here yet) and in Gatling `3.17.0` Enterprise (`slo.group(...).duration`). Also recorded (not natively asserted) in Gatling `simulation.log` and Apache JMeter `rel/v5.6.3` `Transaction Controller` (see [JMeter](jmeter.md#transaction-controller-group-timing)).

## Selection attributes

Borrowed verbatim from OpenTelemetry semantic conventions:

- `http.request.method`
- `http.route`
- `url.template`
- `server.address`
- `server.port`
- `http.response.status_code`
- `error.type` (`error.type: "*"` expresses any error inside `bad`)
- `network.protocol.version`

### Request addressing attributes

| Property | `http.route` | `loadtest.request.name` |
|---|---|---|
| Portable across tools | Yes | No (tool-defined label) |
| Correlates with production metrics | Yes | No |
| Emitted by load generators | Almost none | All surveyed generators |

`loadtest.request.name` (k6 `name` tag, Gatling request name, JMeter sampler label) and `loadtest.group.name` belong to the unsubmitted `loadtest.*` namespace and are not emitted under those literal attribute names by existing load generators.
