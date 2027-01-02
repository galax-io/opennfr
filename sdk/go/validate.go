package opennfr

import (
	"cmp"
	"encoding/json"
	"errors"
	"fmt"
	"slices"
)

// Validate checks s against the format: the schema and the rules it cannot
// express. A set that is not valid gives an *InvalidError.
func (s *RequirementSet) Validate() error {
	_, err := checked(s, noLimit)

	return err
}

// Validate checks r against the format: the schema and the rules it cannot
// express. A report that is not valid gives an *InvalidError.
func (r *EvaluationReport) Validate() error {
	_, err := checked(r, noLimit)

	return err
}

// checked returns doc as JSON, if doc is valid and holds no more than limit
// values.
func checked(doc Document, limit int) ([]byte, error) {
	if isNil(doc) {
		return nil, errNilDocument
	}

	data, err := doc.represent()
	if err != nil {
		if problems := doc.valueProblems(); len(problems) > 0 {
			return nil, invalid(problems...)
		}

		return nil, representationError(err)
	}

	input := parseJSON(data, limit)
	problems := input.problems

	if len(problems) == 0 {
		if problems, err = schemaProblems(doc.kind(), input.value); err != nil {
			return nil, fmt.Errorf("opennfr: check the document: %w", err)
		}
	}

	if len(problems) == 0 {
		problems = doc.ruleProblems()
	}

	if len(problems) > 0 {
		return nil, invalid(problems...)
	}

	return data, nil
}

// representationError reports a document that cannot be written as JSON at all.
func representationError(err error) error {
	code := CodeWrongType

	if value, ok := errors.AsType[*json.UnsupportedValueError](err); ok {
		switch value.Str {
		case "NaN", "+Inf", "-Inf":
			code = CodeNonFiniteNumber
		}
	}

	if errors.Is(err, errGroupsTwice) {
		code = CodeForbiddenCombination
	}

	return invalid(Problem{Code: code, Message: err.Error()})
}

// invalid returns the error of the problems, in the order of the input.
func invalid(problems ...Problem) error {
	slices.SortStableFunc(problems, func(a, b Problem) int {
		return cmp.Or(cmp.Compare(a.Line, b.Line), cmp.Compare(a.Column, b.Column), cmp.Compare(a.Path, b.Path))
	})

	if len(problems) > maxProblems {
		problems = slices.Clone(problems[:maxProblems])
	}

	return &InvalidError{Problems: problems}
}
