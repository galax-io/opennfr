package opennfr

import (
	"fmt"
	"strings"
	"unicode/utf8"
)

// Code says what is wrong with a document. The codes are the ones of the shared
// conformance cases, so that SDKs in other languages report the same ones.
type Code string

// Codes of the input itself: it is not one document that maps onto JSON.
const (
	CodeTooLarge          Code = "too-large"
	CodeSyntax            Code = "syntax"
	CodeEmptyDocument     Code = "empty-document"
	CodeMultipleDocuments Code = "multiple-documents"
	CodeDuplicateKey      Code = "duplicate-key"
	CodeAnchor            Code = "anchor"
	CodeAlias             Code = "alias"
	CodeMergeKey          Code = "merge-key"
	CodeTimestamp         Code = "timestamp"
	CodeNonFiniteNumber   Code = "non-finite-number"
	CodeNonStringKey      Code = "non-string-key"
	CodeNotAnObject       Code = "not-an-object"
)

// Codes of a document of another version or kind than the one asked for.
const (
	CodeUnsupportedAPIVersion Code = "unsupported-api-version"
	CodeWrongKind             Code = "wrong-kind"
)

// Codes of a document the JSON Schema of the format rejects.
const (
	CodeUnknownField         Code = "unknown-field"
	CodeMissingField         Code = "missing-field"
	CodeWrongType            Code = "wrong-type"
	CodeNotAllowedValue      Code = "not-allowed-value"
	CodeBadFormat            Code = "bad-format"
	CodeOutOfRange           Code = "out-of-range"
	CodeForbiddenCombination Code = "forbidden-combination"
)

// Codes of the rules the schema cannot express.
const (
	CodeDuplicatePredicate   Code = "duplicate-predicate"
	CodeGuardTaken           Code = "guard-taken"
	CodeDuplicateRequirement Code = "duplicate-requirement"
	CodeDuplicatePredicateID Code = "duplicate-predicate-id"
	CodeOutcomeMismatch      Code = "outcome-mismatch"
	CodeGuardConsequence     Code = "guard-consequence"
)

// Codes of a report that does not belong to a requirement set.
const (
	CodeSetMismatch         Code = "set-mismatch"
	CodeRequirementMismatch Code = "requirement-mismatch"
	CodeRunGuardMissing     Code = "run-guard-missing"
	CodeRunGuardDiffers     Code = "run-guard-differs"
	CodeRunGuardPaths       Code = "run-guard-paths"
)

// maxQuoted is how much of a text of a document a message repeats.
const maxQuoted = 100

// brief is text as a message repeats it: only its beginning where it is long,
// as one text goes into many messages.
func brief(text string) string {
	if len(text) <= maxQuoted {
		return text
	}

	end := maxQuoted
	for end > 0 && !utf8.RuneStart(text[end]) {
		end--
	}

	return text[:end] + "..."
}

// Problem is one thing wrong with a document.
type Problem struct {
	// Code says what is wrong.
	Code Code
	// Path is the JSON Pointer of the place in the document. It is empty for the
	// document as a whole.
	Path string
	// Line and Column are the place in the input, counted from 1. They are zero
	// when unknown, as for a document built in code.
	Line, Column int
	// Message describes the problem for a person. Its text may change.
	Message string
}

// InvalidError reports a document that is not valid.
type InvalidError struct {
	// Problems holds the problems found by the first check that failed, in the
	// order of the input, and no more than 100 of them.
	Problems []Problem
}

// Error describes the first problem and counts the others.
func (e *InvalidError) Error() string {
	if len(e.Problems) == 0 {
		return "opennfr: invalid document"
	}

	first := e.Problems[0]

	var text strings.Builder

	text.WriteString("opennfr: invalid document: ")
	text.WriteString(string(first.Code))

	if first.Path != "" {
		text.WriteString(" at " + first.Path)
	}

	if first.Line > 0 {
		fmt.Fprintf(&text, " (line %d)", first.Line)
	}

	if first.Message != "" {
		text.WriteString(": " + first.Message)
	}

	if rest := len(e.Problems) - 1; rest > 0 {
		fmt.Fprintf(&text, " (and %d more)", rest)
	}

	return text.String()
}
