package opennfr_test

import (
	"errors"
	"fmt"
	"strings"

	opennfr "github.com/galax-io/opennfr/sdk/go"
)

func ExampleDecode() {
	input := `apiVersion: opennfr.io/v1
kind: RequirementSet
metadata:
  name: checkout
spec:
  requirements:
    - name: checkout-is-fast
      selector: {loadtest.request.name: checkout}
      criteria:
        - {metric: loadtest.request.duration, aggregation: p95, op: lte, treshold: 800, unit: ms}
`

	var set opennfr.RequirementSet

	err := opennfr.Decode(strings.NewReader(input), &set)
	if invalid, ok := errors.AsType[*opennfr.InvalidError](err); ok {
		for _, problem := range invalid.Problems {
			fmt.Println(problem.Line, problem.Code, problem.Path)
		}
	}
	// Output:
	// 10 missing-field /spec/requirements/0/criteria/0/threshold
	// 10 unknown-field /spec/requirements/0/criteria/0/treshold
}
