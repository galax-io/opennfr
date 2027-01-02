# OpenNFR

**One format for load testing requirements and post-run evaluation results, written once and naming no tool.**

*"Checkout answers within 500 ms and fewer than 5 % of its requests fail"* is a requirement that outlives every tool that checks it. OpenNFR writes it down once, as a `RequirementSet`, and records what a run showed as an `EvaluationReport`. Both are YAML or JSON documents with a JSON Schema ([Draft 2020-12](https://json-schema.org/draft/2020-12/schema)), built on OpenTelemetry names and a few `loadtest.*` ones.

## Quick look

This is [`examples/one-request-is-fast.yaml`](examples/one-request-is-fast.yaml), the smallest `RequirementSet` the schema accepts:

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

Read it as one sentence: *of the ungrouped requests recorded as `POST /checkout`, the 95th percentile of `loadtest.request.duration` must be at most 500 ms.* No tool is named anywhere in the document.

## What works today

| You want to | Today |
|---|---|
| write requirements and check the file | the [schemas](schema/opennfr.io/v1/) and `jv`: [tutorial](docs/tutorials/first-requirement-set.md) |
| pass or fail a Gatling run by the file | [`gatling-picatinny`](docs/how-to/check-with-gatling.md), outside this repository, experimental |
| read, check and write documents in code | the [Go SDK](sdk/go/README.md) |
| record what a run showed | the `EvaluationReport` format; [you compute the numbers](docs/how-to/record-evaluation-results.md) |

Nothing in this repository runs a load test or computes a result, and Go is the only language with an SDK.

## Documentation

The [documentation home](docs/index.md) lists the pages by what you want to do.

## Repository map

| Resource | Role |
|---|---|
| [`schema/`](schema/) | The JSON Schemas, which decide what a document may contain |
| [`docs/`](docs/index.md) | Tutorial, how-to guides, reference and explanation |
| [`examples/`](examples/) | Validated `RequirementSet` and `EvaluationReport` documents |
| [`conformance/`](conformance/README.md) | Documents every implementation must accept or refuse alike |
| [`sdk/go/`](sdk/go/README.md) | The Go SDK |
| [`GLOSSARY.md`](GLOSSARY.md) | The terms, each with the rejected alternative |
| [`CONTRIBUTING.md`](CONTRIBUTING.md) | How to propose a change and run the checks |
| `ideas/` | Proposals that are not in the format |

## License

[Apache License 2.0](LICENSE)
