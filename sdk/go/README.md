# OpenNFR Go SDK

Package `opennfr` reads, checks and writes the two documents of the format, `RequirementSet` and
`EvaluationReport`; it computes nothing: it neither measures a run nor decides its outcome.

- Format: `opennfr.io/v1`, with the schemas of release `v0.20.0`.
- Versions: the module has its own, tags `sdk/go/vX.Y.Z`.
- Go: 1.26 or later.
- Task guide: [How to read and write OpenNFR documents in Go](../../docs/how-to/read-and-write-in-go.md).

## Install

```bash
go get github.com/galax-io/opennfr/sdk/go
```

The import path ends in `go`, and the package is `opennfr`:

```go
package requirements

import (
	"io"

	opennfr "github.com/galax-io/opennfr/sdk/go"
)

func read(r io.Reader) (opennfr.RequirementSet, error) {
	var set opennfr.RequirementSet
	err := opennfr.Decode(r, &set)

	return set, err
}
```

## API

### Calls

| Call | Does |
|---|---|
| `Decode(r io.Reader, doc Document) error` | reads the whole input, one document in YAML or JSON; `doc` changes only when it returns nil |
| `Encode(w io.Writer, doc Document) error` | writes one YAML document that `Decode` reads; a document that is invalid or too large writes nothing |
| `doc.Validate() error` | checks a document, such as one built in code |
| `report.ValidateAgainst(set *RequirementSet) error` | checks that a report belongs to a set; checks neither document on its own |
| `UnmarshalJSON` of a document, called by `json.Unmarshal` | reads JSON with the checks of `Decode`, without its limits on bytes, values and `#` |
| `MarshalJSON` of a document, called by `json.Marshal` | writes JSON with the checks of `Validate` |
| `MarshalJSON`, `UnmarshalJSON` of a `Selector` | write and read one object of attributes; reading checks only the types a `Selector` needs |

Read YAML with `Decode` only: `yaml.Unmarshal` runs none of the checks.

### Types

| Type | Is |
|---|---|
| `Document` | the interface of `*RequirementSet` and `*EvaluationReport`; no other type can implement it |
| `Metadata` | the name, display name and annotations of a document |
| `RequirementSet`, `RequirementSetSpec`, `Requirement`, `Selector`, `Predicate` | a requirement set |
| `EvaluationReport`, `EvaluationReportSpec`, `RequirementSetRef`, `Run`, `Evaluator`, `RequirementResult`, `PredicateResult`, `PathResult` | a report |
| `InvalidError`, `Problem`, `Code` | what is wrong with a document |

The fields are those of the format, described in the
[`RequirementSet` reference](../../docs/reference/requirement-set.md) and the
[`EvaluationReport` reference](../../docs/reference/evaluation-report.md). In Go:

- `apiVersion` and `kind` are not fields: the type fixes them.
- `Threshold`, `ActualValue` and `RelativeError` are `json.Number`, so no digit is lost.
- `Selector.Groups` is the attribute `loadtest.group.name`; `Selector.Attributes` holds every other one.
- A decoded value of `Selector.Attributes` or `Run.Attributes` is a `string`, a `json.Number` or a `bool`.
- A nil slice is left out when written. An empty one is written, and is invalid where the schema requires an entry.

### Constants

| Type | Constants |
|---|---|
| untyped | `APIVersion`, which is `opennfr.io/v1` |
| `Op` | `OpLT`, `OpLTE`, `OpGT`, `OpGTE`, `OpEQ`, `OpNEQ` |
| `Outcome` | `OutcomePass`, `OutcomeFail`, `OutcomeNotAssertable` |
| `Reason` | `ReasonThresholdNotMet`, `ReasonGuardViolated`, `ReasonPathNotFound`, `ReasonNoData`, `ReasonUnsupportedConstruct` |
| `PercentileMethod` | `PercentileExact`, `PercentileHDRHistogram`, `PercentileTDigest`, `PercentileFixedBuckets`, `PercentileUnknown` |
| `Code` | one for each code, such as `CodeUnknownField` |
| `Aggregation`, `Unit` | none: the schema states the values |

## Checks

The stages run in this order. The first one that finds a problem is the last.

1. The input is one document that maps one to one onto JSON: no anchors, aliases, merge keys, timestamps,
   non-finite numbers, keys that are not strings or repeated keys. `Decode` reads valid JSON as JSON and anything
   else as YAML, in UTF-8, or in UTF-16 with a byte order mark.
2. The document is an object, and its `apiVersion` and `kind` are those of the type asked for.
3. The JSON Schema of the format.
4. The rules a schema cannot express:
   - in a set, predicate identities are unique within a list, and no requirement guard has the identity of a run
     guard;
   - in a report, requirement names are unique, predicate identifiers are unique within a list, outcomes roll up
     from paths, criteria and requirements, and a violated or not assertable guard limits the outcomes of its
     requirement.

`Decode` and `json.Unmarshal` run stages 1 to 4. `Validate`, `Encode` and `json.Marshal` run stages 1, 3 and 4 on
the JSON form of the value.

`ValidateAgainst` checks a pair: the report names the set, holds its requirements, and lists every run guard of
the set in each of them, with the same result in all and without paths.

`ValidateAgainst` does not compare criteria, thresholds or requirement guards with the set, and no check compares
an actual value with its threshold: a report that passes these checks can still state a wrong outcome.

## Errors

A document that is not valid gives an `*InvalidError`. Its `Problems` are those of the stage that failed, ordered
by line, column and path, and no more than 100. `Error()` describes the first and counts the others.

| `Problem` field | Holds |
|---|---|
| `Code` | what is wrong |
| `Path` | a JSON Pointer into the document, in a pair into the report; empty for the document as a whole |
| `Line`, `Column` | the place in the input, counted from 1; zero when unknown, as for a document built in code |
| `Message` | a description for a person; its text may change |

The codes are those of [the conformance cases](../../conformance/README.md), which this package runs, and
`too-large` for the [limits](#limits).

These errors are not an `*InvalidError`: a nil document or set, a failed read or write, and, from
`json.Unmarshal`, input that is not JSON. `json.Marshal` wraps the `*InvalidError` in a `*json.MarshalerError`,
which `errors.As` looks through.

## Limits

Each limit is reported as `too-large`.

| Limit | Value | Applies to |
|---|---|---|
| size of the input, or of the YAML written | 4 MiB | `Decode`, `Encode` |
| values: objects, lists and scalars | 200,000 | `Decode`, `Encode` |
| `#` characters in YAML text | 10,000 | `Decode`, `Encode` |
| nesting of objects and lists | 64 deep | every check of a single document |
| a key | 1,024 bytes | every check of a single document |
| a number | 1,000 characters, and an exponent of at most 1,000 either way | every check of a single document |

The limit on `#` is there because the YAML library takes minutes over many comments under deep nesting.

- `Decode` refuses, as `syntax`, YAML with a line that begins with `%TAG`: the YAML library copies the prefix of
  such a directive into every value that uses it. Of the other directives it reads `%YAML 1.1` only.
- A number that does not fit a 64-bit float is `non-finite-number`. An unquoted YAML number that large, such as
  `1e400`, is read as a string instead, so a numeric field reports `wrong-type`.
- YAML numbers are decimal as YAML 1.2 has them: `010` is ten.
- Memory grows with the size of the input: a YAML input of 4 MiB can take about 800 MiB while it is read, so a
  server should limit what it accepts to what it expects.
