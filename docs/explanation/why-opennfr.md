# About the problem OpenNFR solves

A performance requirement — *"checkout answers within 500 ms and fewer than 5 % of its requests fail"* — outlives every tool that ever checks it. Yet today it is usually rewritten from scratch for each load generator, in that tool's grammar, using that tool's metric names and that tool's notion of failure:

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

Three grammars, three metric vocabularies, three notions of failure — and none survives a move to another tool.

## Why existing formats did not fit

Six obvious predecessors and adjacent specifications were surveyed against primary documentation (all checked `2026-12-10`):

- **OpenSLO** ([v1 SLO schema](https://openslo.com/schema/v1/slo/), checked `2026-12-10`) describes a production service over a rolling or calendar `timeWindow` with an error budget (`budgetingMethod`), not a single load-test run with a pass/fail gate. OpenNFR deliberately borrows OpenSLO's Kubernetes-style envelope, `op` values (`lt`, `lte`, `gt`, `gte`), and `good`/`bad` ratio framing so that pre-release requirements and production SLOs read alike on either side of a release.
- **Keptn** ([Keptn v1 `slo.yaml`](https://v1.keptn.sh/docs/1.0.x/reference/files/slo/) — EOL `2023-12-22` — and [Keptn `AnalysisDefinition` CRD](https://keptn.sh/stable/docs/reference/crd-reference/analysisdefinition/), checked `2026-12-10`) targets CI quality gates using its own vocabulary: first `slo.yaml` objectives with string criteria, later Kubernetes CRDs.
- **k6 thresholds** ([k6 Thresholds docs](https://grafana.com/docs/k6/latest/using-k6/thresholds/), checked `2026-12-10`) embed assertions directly inside k6 test scripts over k6's own metric names and tag filters, coupling the requirement to the script and the tool.
- **Taurus PassFail** ([Taurus Pass/Fail Criteria docs](https://gettaurus.org/docs/PassFail/), checked `2026-12-10`) encodes pass/fail rules in a custom string grammar over Taurus KPI subjects.
- **gatling-picatinny's `assertionFromYaml`** ([Assertions reference](https://github.com/galax-io/gatling-picatinny/blob/main/docs/reference/transactions-and-assertions.md#legacy-nfr-yaml-assertions-deprecated-since-1180), [Deprecations reference](https://github.com/galax-io/gatling-picatinny/blob/main/docs/reference/deprecations.md#assertions), [v1.18.0 release](https://github.com/galax-io/gatling-picatinny/releases/tag/v1.18.0), checked `2026-12-10`) tied YAML assertions directly to Gatling's model and has been deprecated since `v1.18.0` (slated for removal no earlier than `2.0.0`).
- **SLA4OAI** ([1.0.0-Draft specification](https://github.com/isa-group/SLA4OAI-Specification/blob/master/versions/1.0.0-Draft.md), checked `2026-12-10`) extends OpenAPI (`x-sla`) for API service-level agreements — usage plans, quotas, and rate limits — which are commercial contracts rather than load-test criteria.

## Why OpenTelemetry output alone does not solve portability

One negative finding shapes the entire format: **no load generator publishes OpenTelemetry semantic convention names.**

OTLP transport support is common — [k6](https://grafana.com/docs/k6/latest/results-output/real-time/opentelemetry/), [Locust](https://docs.locust.io/en/stable/telemetry.html), [Artillery](https://www.artillery.io/docs/observability), and [Gatling Enterprise](https://docs.gatling.io/integrations/observability-tools/otel/) all ship it (checked `2026-12-10`) — but OTLP is a transport, not a vocabulary. One tool emits `k6_http_req_duration` in milliseconds while another names the same measurement differently in seconds. Knowing a tool emits OpenTelemetry metrics does not tell you what a portable requirement can refer to.
