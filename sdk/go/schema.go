package opennfr

import (
	"bytes"
	"cmp"
	"embed"
	"errors"
	"fmt"
	"slices"
	"strings"
	"sync"

	"github.com/santhosh-tekuri/jsonschema/v6"
	"github.com/santhosh-tekuri/jsonschema/v6/kind"
)

// schemaFiles holds copies of the schemas of the repository, which
// TestSchema_CopiesEqualTheRepository keeps equal to them.
//
//go:embed schema/*.schema.json
var schemaFiles embed.FS

var compiledSchemas = sync.OnceValues(compileSchemas)

func compileSchemas() (map[string]*jsonschema.Schema, error) {
	files := map[string]string{
		"RequirementSet":   "requirementset.schema.json",
		"EvaluationReport": "evaluationreport.schema.json",
	}
	compiler := jsonschema.NewCompiler()
	compiled := make(map[string]*jsonschema.Schema, len(files))

	for kind, file := range files {
		data, err := schemaFiles.ReadFile("schema/" + file)
		if err != nil {
			return nil, fmt.Errorf("read the schema of %s: %w", kind, err)
		}

		document, err := jsonschema.UnmarshalJSON(bytes.NewReader(data))
		if err != nil {
			return nil, fmt.Errorf("parse the schema of %s: %w", kind, err)
		}

		url := "https://opennfr.io/schema/v1/" + file
		if err := compiler.AddResource(url, document); err != nil {
			return nil, fmt.Errorf("add the schema of %s: %w", kind, err)
		}

		if compiled[kind], err = compiler.Compile(url); err != nil {
			return nil, fmt.Errorf("compile the schema of %s: %w", kind, err)
		}
	}

	return compiled, nil
}

// schemaProblems checks value against the schema of the kind.
func schemaProblems(documentKind string, value any) ([]Problem, error) {
	schemas, err := compiledSchemas()
	if err != nil {
		return nil, err
	}

	err = schemas[documentKind].Validate(value)
	if err == nil {
		return nil, nil
	}

	failed, ok := errors.AsType[*jsonschema.ValidationError](err)
	if !ok {
		return nil, fmt.Errorf("check the schema of %s: %w", documentKind, err)
	}

	problems := leafProblems(failed)
	slices.SortFunc(problems, func(a, b Problem) int {
		return cmp.Or(cmp.Compare(a.Path, b.Path), cmp.Compare(a.Code, b.Code))
	})

	return slices.CompactFunc(problems, func(a, b Problem) bool { return a.Path == b.Path && a.Code == b.Code }), nil
}

// leafProblems turns the leaves of a tree of schema errors into problems. A
// failed anyOf or oneOf is one problem at its place.
func leafProblems(failed *jsonschema.ValidationError) []Problem {
	var path strings.Builder

	for _, name := range failed.InstanceLocation {
		path.WriteString("/" + pointerEscaper.Replace(name))
	}

	var below []Problem
	for _, cause := range failed.Causes {
		below = append(below, leafProblems(cause)...)
	}

	switch failed.ErrorKind.(type) {
	case *kind.AnyOf, *kind.OneOf:
		return []Problem{branchProblem(path.String(), below)}
	}

	if len(failed.Causes) > 0 {
		return below
	}

	return keywordProblems(path.String(), failed.ErrorKind)
}

func branchProblem(path string, branches []Problem) Problem {
	problem := Problem{Code: CodeNotAllowedValue, Path: path, Message: "none of the allowed shapes matches"}

	if len(branches) == 0 {
		return problem
	}

	code := branches[0].Code
	if slices.ContainsFunc(branches, func(branch Problem) bool { return branch.Code != code }) {
		return problem
	}

	problem.Code = code
	if code == CodeMissingField {
		problem.Message = "one of several fields is required"
	}

	return problem
}

func keywordProblems(path string, failed jsonschema.ErrorKind) []Problem {
	at := func(code Code, message string) []Problem {
		return []Problem{{Code: code, Path: path, Message: message}}
	}

	switch failed := failed.(type) {
	case *kind.Required:
		problems := make([]Problem, 0, len(failed.Missing))
		for _, name := range failed.Missing {
			problems = append(problems, Problem{
				Code: CodeMissingField, Path: child(path, name), Message: "the field is required",
			})
		}

		return problems
	case *kind.AdditionalProperties:
		problems := make([]Problem, 0, len(failed.Properties))
		for _, name := range failed.Properties {
			problems = append(problems, Problem{
				Code: CodeUnknownField, Path: child(path, name), Message: "the field is not known here",
			})
		}

		return problems
	case *kind.Type:
		return at(CodeWrongType, fmt.Sprintf("got %s, want %s", failed.Got, strings.Join(failed.Want, " or ")))
	case *kind.Enum:
		return at(CodeNotAllowedValue, fmt.Sprintf("must be one of %v", failed.Want))
	case *kind.Const:
		return at(CodeNotAllowedValue, fmt.Sprintf("must be %v", failed.Want))
	case *kind.Pattern:
		return at(CodeBadFormat, "does not match "+failed.Want)
	case *kind.MinLength, *kind.MaxLength:
		return at(CodeBadFormat, "the length is out of bounds")
	case *kind.Minimum, *kind.Maximum, *kind.ExclusiveMinimum, *kind.ExclusiveMaximum:
		return at(CodeOutOfRange, "the number is out of bounds")
	case *kind.MinItems, *kind.MaxItems, *kind.MinProperties, *kind.MaxProperties:
		return at(CodeOutOfRange, "the number of entries is out of bounds")
	case *kind.Not, *kind.FalseSchema:
		return at(CodeForbiddenCombination, "not allowed beside the other fields")
	default:
		return at(CodeNotAllowedValue, "does not satisfy the schema")
	}
}
