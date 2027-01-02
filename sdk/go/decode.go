package opennfr

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
)

// maxBytes is the size of the largest input Decode reads.
const maxBytes = 4 << 20

var errNilDocument = errors.New("opennfr: nil document")

// Document is a document of the format: a *RequirementSet or a
// *EvaluationReport.
type Document interface {
	// Validate checks the document against the format.
	Validate() error

	kind() string
	represent() ([]byte, error)
	load(data []byte) ([]Problem, error)
	ruleProblems() []Problem
	valueProblems() []Problem
}

var (
	_ Document = (*RequirementSet)(nil)
	_ Document = (*EvaluationReport)(nil)
)

// Decode reads the whole input, YAML or JSON, into doc: one input holds one
// document. A document that is not valid gives an *InvalidError, and doc is
// changed only when Decode returns nil.
func Decode(r io.Reader, doc Document) error {
	if isNil(doc) {
		return errNilDocument
	}

	data, err := io.ReadAll(io.LimitReader(r, maxBytes+1))
	if err != nil {
		return fmt.Errorf("opennfr: read the document: %w", err)
	}

	if len(data) > maxBytes {
		return invalid(tooLarge())
	}

	return read(doc, parseInput(data, maxValues))
}

func tooLarge() Problem {
	return Problem{Code: CodeTooLarge, Message: fmt.Sprintf("a document is no larger than %d bytes", maxBytes)}
}

// UnmarshalJSON reads a JSON document into s and checks it as Decode does.
func (s *RequirementSet) UnmarshalJSON(data []byte) error {
	if s == nil {
		return errNilDocument
	}

	return read(s, parseJSON(data, noLimit))
}

// UnmarshalJSON reads a JSON document into r and checks it as Decode does.
func (r *EvaluationReport) UnmarshalJSON(data []byte) error {
	if r == nil {
		return errNilDocument
	}

	return read(r, parseJSON(data, noLimit))
}

// envelope is a document as it is written: its metadata and spec, and the
// apiVersion and kind that its Go type stands for.
type envelope[T any] struct {
	APIVersion string   `json:"apiVersion"`
	Kind       string   `json:"kind"`
	Metadata   Metadata `json:"metadata"`
	Spec       T        `json:"spec"`
}

func (s *RequirementSet) kind() string { return "RequirementSet" }

func (r *EvaluationReport) kind() string { return "EvaluationReport" }

func (s *RequirementSet) represent() ([]byte, error) {
	return json.Marshal(envelope[RequirementSetSpec]{APIVersion, s.kind(), s.Metadata, s.Spec})
}

func (r *EvaluationReport) represent() ([]byte, error) {
	return json.Marshal(envelope[EvaluationReportSpec]{APIVersion, r.kind(), r.Metadata, r.Spec})
}

func (s *RequirementSet) load(data []byte) ([]Problem, error) {
	var wire envelope[RequirementSetSpec]
	if err := unmarshalNumbers(data, &wire); err != nil {
		return nil, err
	}

	loaded := RequirementSet{Metadata: wire.Metadata, Spec: wire.Spec}
	if problems := loaded.ruleProblems(); len(problems) > 0 {
		return problems, nil
	}

	*s = loaded

	return nil, nil
}

func (r *EvaluationReport) load(data []byte) ([]Problem, error) {
	var wire envelope[EvaluationReportSpec]
	if err := unmarshalNumbers(data, &wire); err != nil {
		return nil, err
	}

	loaded := EvaluationReport{Metadata: wire.Metadata, Spec: wire.Spec}
	if problems := loaded.ruleProblems(); len(problems) > 0 {
		return problems, nil
	}

	*r = loaded

	return nil, nil
}

func read(doc Document, input parsed) error {
	problems := input.problems
	if len(problems) == 0 {
		problems = headerProblems(input.value, doc.kind())
	}

	if len(problems) == 0 {
		var err error
		if problems, err = checkAndLoad(doc, input.value); err != nil {
			return fmt.Errorf("opennfr: read the document: %w", err)
		}
	}

	if len(problems) == 0 {
		return nil
	}

	input.root.locate(problems)

	return invalid(problems...)
}

func checkAndLoad(doc Document, value any) ([]Problem, error) {
	problems, err := schemaProblems(doc.kind(), value)
	if err != nil || len(problems) > 0 {
		return problems, err
	}

	data, err := json.Marshal(value)
	if err != nil {
		return nil, err
	}

	return doc.load(data)
}

func headerProblems(value any, kind string) []Problem {
	object, ok := value.(map[string]any)
	if !ok {
		return []Problem{{Code: CodeNotAnObject, Message: "a document is an object"}}
	}

	var problems []Problem

	if version, found := object["apiVersion"]; found && version != APIVersion {
		problems = append(problems, Problem{
			Code: CodeUnsupportedAPIVersion, Path: "/apiVersion", Message: "the supported apiVersion is " + APIVersion,
		})
	}

	if got, found := object["kind"]; found && got != kind {
		problems = append(problems, Problem{Code: CodeWrongKind, Path: "/kind", Message: "the kind asked for is " + kind})
	}

	return problems
}

func isNil(doc Document) bool {
	switch doc := doc.(type) {
	case *RequirementSet:
		return doc == nil
	case *EvaluationReport:
		return doc == nil
	default:
		return doc == nil
	}
}
