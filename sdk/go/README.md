# OpenNFR Go SDK

Reads, checks and writes the two documents of the format, `RequirementSet` and `EvaluationReport`. It computes
nothing: it neither measures a run nor decides its outcome.

Format: `opennfr.io/v1`, with the schemas of release `v0.20.0`. The SDK has versions of its own, tags
`sdk/go/vX.Y.Z`.

```bash
go get github.com/galax-io/opennfr/sdk/go
```

## Use

```go
file, err := os.Open("checkout.yaml")
if err != nil {
	return err
}
defer file.Close()

var set opennfr.RequirementSet
if err := opennfr.Decode(file, &set); err != nil {
	if invalid, ok := errors.AsType[*opennfr.InvalidError](err); ok {
		for _, p := range invalid.Problems {
			fmt.Println(p.Line, p.Path, p.Code, p.Message)
		}
	}

	return err
}

return opennfr.Encode(os.Stdout, &set)
```

| Call | Does |
|---|---|
| `Decode(r, &doc)` | reads one document, YAML or JSON; `doc` changes only when it returns nil |
| `Encode(w, &doc)` | writes one YAML document; a document that is not valid writes nothing |
| `json.Unmarshal`, `json.Marshal` | check as `Decode` and `Encode` do |
| `doc.Validate()` | checks a document built in code |
| `report.ValidateAgainst(&set)` | checks that a report belongs to a set |

Read YAML with `Decode` only: `yaml.Unmarshal` checks nothing.

## What is checked

1. The input is one document that maps one to one onto JSON: no anchors, aliases, merge keys, timestamps,
   non-finite numbers, keys that are not strings or repeated keys.
2. `apiVersion` and `kind` are those of the type asked for.
3. The JSON Schema of the format.
4. The rules a schema cannot express: predicate identity, run guards, outcome roll-up.
5. For a pair, `ValidateAgainst`: the report names the set, holds its requirements and lists every run guard in
   each of them.

Every problem is a `Code`, a JSON Pointer and, where the input is known, a line and a column. The codes are those
of [the conformance cases](../../conformance/README.md), which this package runs.

## Limits

`Decode` refuses, with `too-large`, an input over 4 MiB, one of more than 200,000 values, or a YAML document with
more than 10,000 `#`, as the YAML library takes minutes over many comments under deep nesting. Every read, and
`json.Unmarshal` and `Validate` too, refuses with `too-large` objects or lists nested more than 64 deep, a key
over 1,024 bytes, and a number of more than 1,000 characters or with an exponent beyond 1,000. A number that
does not fit a 64-bit float is `non-finite-number`.

`Decode` refuses a `%TAG` directive as `syntax`: the YAML library copies its prefix into every value that uses
it. Of the other directives it reads `%YAML 1.1` only. `Encode` refuses, with `too-large`, a document `Decode`
would refuse for its size.

YAML numbers are decimal as YAML 1.2 has them: `010` is ten.

An `InvalidError` holds the first 100 problems. Memory grows with the size of the input: a YAML input of 4 MiB
can take about 800 MiB while it is read, so a server should limit what it accepts to what it expects.
