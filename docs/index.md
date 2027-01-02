# OpenNFR Documentation

OpenNFR is an open format for load testing requirements (`RequirementSet`) and post-run evaluation results (`EvaluationReport`) that names no tool. The [schemas](../schema/) decide what a document may contain. This repository runs no load test and computes no result.

## Find a page by what you want to do

| I want to | Read |
|---|---|
| write my first requirement file | [Tutorial](tutorials/first-requirement-set.md) |
| express latency, error-rate and load requirements | [How-to](how-to/express-requirements.md) |
| pass or fail a Gatling run by the file, also in CI | [How-to](how-to/check-with-gatling.md) |
| check a file before anyone relies on it | [How-to](how-to/validate-documents.md) |
| record what a run showed | [How-to](how-to/record-evaluation-results.md) |
| read and write documents in Go | [How-to](how-to/read-and-write-in-go.md), [Go SDK](../sdk/go/README.md) |
| build another implementation | [Conformance cases](../conformance/README.md) |
| know what a field means | [`RequirementSet`](reference/requirement-set.md), [`EvaluationReport`](reference/evaluation-report.md), [units and names](reference/units-and-names.md) |
| know what a load tool can assert | [Gatling](reference/gatling.md), [JMeter](reference/jmeter.md) |
| understand why the format exists and why it looks like this | [Explanation](explanation/index.md) |
| change the format | [Contributing](../CONTRIBUTING.md) |

## Sections

- [Tutorials](tutorials/index.md): a lesson that ends with a working file.
- [How-to guides](how-to/index.md): steps for one task.
- [Reference](reference/index.md): every field, unit and target limit.
- [Explanation](explanation/index.md): the reasons behind the format.

Also: the [glossary](../GLOSSARY.md) and the [examples](../examples/).
