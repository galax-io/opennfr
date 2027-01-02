# How to express latency, error-rate, and load-guard requirements

Write a `RequirementSet` YAML document when you need a tool-agnostic specification of what a load test must establish.

## Select the requests or groups you care about

Start from the envelope (`apiVersion: opennfr.io/v1`, `kind: RequirementSet`) and add one entry in `spec.requirements` per requirement sentence. Choose the `selector` shape that matches your scope:

- **One ungrouped request:** set `loadtest.request.name` without `loadtest.group.name`:

  ```yaml
  selector:
    loadtest.request.name: POST /checkout
  ```

- **One request inside nested groups:** list the enclosing groups outermost first in `loadtest.group.name`:

  ```yaml
  selector:
    loadtest.group.name: [Checkout, Payment]
    loadtest.request.name: POST /pay
  ```

- **Every recorded request position separately:** set `loadtest.request.name: "*"` so no slow endpoint can hide behind a fast average:

  ```yaml
  selector:
    loadtest.request.name: "*"
  ```

- **The whole run pooled together:** write `selector: {}` explicitly.

- **A multi-step transaction group:** omit `loadtest.request.name` and pass `loadtest.group.name` alone:

  ```yaml
  selector:
    loadtest.group.name: [Checkout]
  ```

See [the `RequirementSet` reference](../reference/requirement-set.md#selector) for the full matching and quantification rules.

## Add latency, error-rate, and throughput criteria

Write all predicates for that selection under `criteria`.

- **Latency percentile or bound:** use `metric: loadtest.request.duration` for single operations:

  ```yaml
  criteria:
    - metric: loadtest.request.duration
      aggregation: p99
      op: lte
      threshold: 500
      unit: ms
    - metric: loadtest.request.duration
      aggregation: max
      op: lte
      threshold: 1000
      unit: ms
  ```

- **Group duration:** under a group-only selector, choose the metric that matches whether think time and pauses belong in the budget:
  - Use `metric: loadtest.group.duration` for wall-clock duration including pauses and timers. Gatling cannot assert it, and `gatling-picatinny` 1.32.1 [checks the cumulated time instead](check-with-gatling.md#read-the-verdict-and-the-exit-code), with only a warning.
  - Use `metric: loadtest.group.cumulated_duration` for the sum of enclosed operation durations excluding pauses and timers.
  - Check [Gatling](../reference/gatling.md#metrics) or [JMeter](../reference/jmeter.md) before relying on native tool rendering for group metrics.

- **Error share or error count:** use `bad: {error.type: "*"}` with `aggregation: rate` (in `%` or `1`) or `aggregation: count` (in `{request}`; for group traversals see the [units by shape](../reference/requirement-set.md#predicate-composition-rules)):

  ```yaml
  - bad: {error.type: "*"}
    aggregation: rate
    op: lte
    threshold: 5
    unit: "%"
  - bad: {error.type: "*"}
    aggregation: count
    op: lte
    threshold: 20
    unit: "{request}"
  ```

- **Two predicates with the same `aggregation` in one list:** give at least one a distinct `name` so predicate identities do not collide:

  ```yaml
  criteria:
    - bad: {error.type: "*"}
      aggregation: rate
      op: lte
      threshold: 5
      unit: "%"
    - name: min-request-rate
      aggregation: rate
      op: gte
      threshold: 100
      unit: "{request}/s"
  ```

See [the `RequirementSet` reference](../reference/requirement-set.md#predicate) and [Units and Names](../reference/units-and-names.md) for allowed aggregations, operators, and units.

## Guard against an under-delivered test run

If your latency or error criteria assume the generator reached a minimum load, write that condition once in `spec.guards`, beside the requirements:

```yaml
spec:
  guards:
    - displayName: Reached the target rate
      aggregation: rate
      op: gte
      threshold: 200
      unit: "{request}/s"
  requirements:
    - name: checkout
      selector: {loadtest.request.name: POST /checkout}
      criteria:
        - {metric: loadtest.request.duration, aggregation: p99, op: lte, threshold: 500, unit: ms}
```

Every requirement of the document assumes it. It is stated over all requests of the run, so a count or rate in it counts requests. Check that your renderer reads `spec.guards`: `gatling-picatinny` 1.32.1 [ignores it without an error](check-with-gatling.md#move-run-guards-under-a-requirement) (checked `2027-01-02`). Use `guards` under one requirement for a condition about the requests that requirement selects. Under a quantified `{loadtest.request.name: "*"}` selector such a guard applies per observed request position and passes vacuously when no request is recorded. See [About OpenNFR's design decisions](../explanation/design-decisions.md#guards-vs-criteria-and-the-three-outcome-model) for background on guards.

For complete validated examples, inspect [`examples/one-request-is-fast.yaml`](../../examples/one-request-is-fast.yaml), [`examples/fast-and-reliable.yaml`](../../examples/fast-and-reliable.yaml), [`examples/every-request-is-fast.yaml`](../../examples/every-request-is-fast.yaml), and [`examples/the-run-held-up.yaml`](../../examples/the-run-held-up.yaml), then [validate your document](validate-documents.md).
