# How to read and write OpenNFR documents in Go

## Goal

Read, check and write `RequirementSet` and `EvaluationReport` documents in a Go CLI or server with the Go SDK,
which runs the [conformance cases](../../conformance/README.md) that every implementation must treat alike. The
SDK computes nothing: it does not measure or judge a run.

## Prerequisites

- Go 1.26 or later.
- A Go module for your program.

## Steps

### Add the SDK

```bash
go get github.com/galax-io/opennfr/sdk/go
```

### Read a file and report every problem

`Decode` reads one document, YAML or JSON. Do not use `yaml.Unmarshal` instead: it checks nothing. For an invalid
document `Decode` returns an `*InvalidError` that lists the problems.

Save this as `main.go`:

```go
package main

import (
	"errors"
	"fmt"
	"io"
	"os"

	opennfr "github.com/galax-io/opennfr/sdk/go"
)

func main() {
	if len(os.Args) != 2 {
		fmt.Fprintln(os.Stderr, "usage: check <requirement-set>")
		os.Exit(2)
	}

	var set opennfr.RequirementSet
	if err := readFile(os.Args[1], &set); err != nil {
		printProblems(os.Stderr, os.Args[1], err)
		os.Exit(1)
	}

	fmt.Println(set.Metadata.Name, "is valid")
}

func readFile(path string, doc opennfr.Document) error {
	file, err := os.Open(path)
	if err != nil {
		return err
	}
	defer file.Close()

	return opennfr.Decode(file, doc)
}

func printProblems(w io.Writer, name string, err error) {
	invalid, ok := errors.AsType[*opennfr.InvalidError](err)
	if !ok {
		fmt.Fprintln(w, err)

		return
	}

	for _, p := range invalid.Problems {
		at := name
		if p.Line > 0 {
			at = fmt.Sprintf("%s:%d:%d", name, p.Line, p.Column)
		}

		fmt.Fprintln(w, at, p.Code, p.Path, p.Message)
	}
}
```

`Problems` holds what the first failing check found, at most 100 entries. Run again after fixing them: a later
check may find more. In your code, branch on `Code` and `Path`, not on `Message`, whose text may change.

### Check a report against its set

`ValidateAgainst` checks that a report belongs to a set; it does not compare [criteria, thresholds or values](../../sdk/go/README.md#checks). It does not check either document on its own: `Decode`
has done that here. For a document built in code, call `Validate` first.

```go
func checkPair(set *opennfr.RequirementSet, reportPath string) error {
	var report opennfr.EvaluationReport
	if err := readFile(reportPath, &report); err != nil {
		return err
	}

	return report.ValidateAgainst(set)
}
```

Call it at the end of `main`:

```go
if err := checkPair(&set, "report.yaml"); err != nil {
	printProblems(os.Stderr, "report.yaml", err)
	os.Exit(1)
}
```

These problems have no line. Their `Path` points into the report:

```text
report.yaml requirement-mismatch /spec/requirements the report and the set hold different requirements; not in the report: checkout-is-fast; not in the set: checkout-is-quick
```

### Build a document and write it

Add this function, which also needs the `bytes` import, and call `writeSet("checkout.yaml")`:

```go
func writeSet(path string) error {
	set := opennfr.RequirementSet{
		Metadata: opennfr.Metadata{Name: "checkout"},
		Spec: opennfr.RequirementSetSpec{
			Requirements: []opennfr.Requirement{{
				Name: "checkout-is-fast",
				Selector: opennfr.Selector{
					Groups:     []string{"Checkout"},
					Attributes: map[string]any{"loadtest.request.name": "POST /checkout"},
				},
				Criteria: []opennfr.Predicate{{
					Metric:      "loadtest.request.duration",
					Aggregation: "p95",
					Op:          opennfr.OpLTE,
					Threshold:   "800",
					Unit:        "ms",
				}},
			}},
		},
	}

	var out bytes.Buffer
	if err := opennfr.Encode(&out, &set); err != nil {
		return err
	}

	return os.WriteFile(path, out.Bytes(), 0o644)
}
```

- Put group names in `Selector.Groups` and every other attribute in `Selector.Attributes`.
- `Threshold` is a `json.Number`: give it the text of the number.
- `Encode` writes `apiVersion` and `kind`, which the Go types do not hold.
- `Encode` writes nothing for an invalid document. Encoding into a buffer first keeps the existing file in that
  case.
- For a report, call `ValidateAgainst` before `Encode`, which checks the report alone.

The file it writes:

```yaml
apiVersion: opennfr.io/v1
kind: RequirementSet
metadata:
  name: checkout
spec:
  requirements:
    - name: checkout-is-fast
      selector:
        loadtest.group.name:
          - Checkout
        loadtest.request.name: POST /checkout
      criteria:
        - metric: loadtest.request.duration
          aggregation: p95
          op: lte
          threshold: 800
          unit: ms
```

### Limit the input size in a server

Wrap the request body in `http.MaxBytesReader`, set to the largest document you expect. `Decode` has
[limits of its own](../../sdk/go/README.md), but memory grows with the size of the input. Give the body to
`Decode`: `json.Unmarshal` and `json.Decoder` do not limit the size of the input.

Add this handler, which also needs the `net/http` import:

```go
func handleSet(w http.ResponseWriter, r *http.Request) {
	var set opennfr.RequirementSet

	err := opennfr.Decode(http.MaxBytesReader(w, r.Body, 64<<10), &set)
	if _, ok := errors.AsType[*http.MaxBytesError](err); ok {
		http.Error(w, "the document is too large", http.StatusRequestEntityTooLarge)

		return
	}

	if _, ok := errors.AsType[*opennfr.InvalidError](err); ok {
		w.WriteHeader(http.StatusUnprocessableEntity)
		printProblems(w, "request", err)

		return
	}

	if err != nil {
		http.Error(w, "cannot read the document", http.StatusBadRequest)

		return
	}

	w.WriteHeader(http.StatusNoContent)
}
```

## Final Result

Save a set with a misspelled field as `checkout.yaml`:

```yaml
apiVersion: opennfr.io/v1
kind: RequirementSet
metadata:
  name: checkout
spec:
  requirements:
    - name: checkout-is-fast
      selector: {loadtest.request.name: checkout}
      criteria:
        - {metric: loadtest.request.duration, aggregation: p95, op: lte, treshold: 800, unit: ms}
```

With `main.go` as shown under "Read a file and report every problem", `go run . checkout.yaml` prints:

```text
checkout.yaml:10:11 missing-field /spec/requirements/0/criteria/0/threshold the field is required
checkout.yaml:10:74 unknown-field /spec/requirements/0/criteria/0/treshold the field is not known here
exit status 1
```

Rename `treshold` to `threshold` and run it again:

```text
checkout is valid
```

## Next Steps

- [Go SDK README](../../sdk/go/README.md): calls, checks and limits.
- [Conformance cases](../../conformance/README.md): codes and paths.
- [`RequirementSet` reference](../reference/requirement-set.md) and
  [`EvaluationReport` reference](../reference/evaluation-report.md): every field.
- [How to express requirements](express-requirements.md) and
  [how to record evaluation results](record-evaluation-results.md): what to put in the documents.
