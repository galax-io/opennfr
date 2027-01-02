package opennfr_test

import (
	"cmp"
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	opennfr "github.com/galax-io/opennfr/sdk/go"
)

const conformanceDir = "../../conformance"

type finding struct {
	Code opennfr.Code `json:"code"`
	Path string       `json:"path"`
}

func documentKinds() map[string]func() opennfr.Document {
	return map[string]func() opennfr.Document{
		"requirementset":   func() opennfr.Document { return &opennfr.RequirementSet{} },
		"evaluationreport": func() opennfr.Document { return &opennfr.EvaluationReport{} },
	}
}

func readFile(t *testing.T, path string) []byte {
	t.Helper()

	data, err := os.ReadFile(filepath.Clean(path))
	if err != nil {
		t.Fatal(err)
	}

	return data
}

func glob(t *testing.T, pattern ...string) []string {
	t.Helper()

	matches, err := filepath.Glob(filepath.Join(pattern...))
	if err != nil {
		t.Fatal(err)
	}

	return matches
}

func caseFiles(t *testing.T, kind, verdict string) []string {
	t.Helper()

	dir := filepath.Join(conformanceDir, kind, verdict)
	files := append(glob(t, dir, "*.yaml"), glob(t, dir, "*.json")...)
	files = slices.DeleteFunc(files, func(file string) bool { return strings.HasSuffix(file, ".errors.json") })

	if len(files) == 0 {
		t.Fatalf("%s holds no case", dir)
	}

	slices.Sort(files)

	return files
}

func decodeFile(t *testing.T, path string, doc opennfr.Document) error {
	t.Helper()

	file, err := os.Open(filepath.Clean(path))
	if err != nil {
		t.Fatal(err)
	}

	defer func() {
		if err := file.Close(); err != nil {
			t.Error(err)
		}
	}()

	return opennfr.Decode(file, doc)
}

func readFindings(t *testing.T, path string) []finding {
	t.Helper()

	var findings []finding
	if err := json.Unmarshal(readFile(t, path), &findings); err != nil {
		t.Fatalf("%s: %v", path, err)
	}

	if len(findings) == 0 {
		t.Fatalf("%s expects no problem", path)
	}

	return findings
}

func sortFindings(findings []finding) {
	slices.SortFunc(findings, func(a, b finding) int {
		return cmp.Or(cmp.Compare(a.Path, b.Path), cmp.Compare(a.Code, b.Code))
	})
}

func findingsOf(t *testing.T, err error) []finding {
	t.Helper()

	invalid, ok := errors.AsType[*opennfr.InvalidError](err)
	if !ok {
		t.Fatalf("error = %v, want *opennfr.InvalidError", err)
	}

	findings := make([]finding, 0, len(invalid.Problems))
	for _, problem := range invalid.Problems {
		findings = append(findings, finding{Code: problem.Code, Path: problem.Path})
	}

	sortFindings(findings)

	return findings
}

func requireFindings(t *testing.T, err error, expectedFile string) {
	t.Helper()

	want := readFindings(t, expectedFile)
	sortFindings(want)

	if got := findingsOf(t, err); !slices.Equal(got, want) {
		t.Errorf("problems = %v, want %v\nerror: %v", got, want, err)
	}
}

func TestDecode_Conformance(t *testing.T) {
	t.Parallel()

	for kind, newDocument := range documentKinds() {
		for _, file := range caseFiles(t, kind, "valid") {
			t.Run(kind+"/valid/"+filepath.Base(file), func(t *testing.T) {
				t.Parallel()

				if err := decodeFile(t, file, newDocument()); err != nil {
					t.Errorf("Decode() = %v, want nil", err)
				}
			})
		}

		for _, file := range caseFiles(t, kind, "invalid") {
			t.Run(kind+"/invalid/"+filepath.Base(file), func(t *testing.T) {
				t.Parallel()

				expected := strings.TrimSuffix(file, filepath.Ext(file)) + ".errors.json"
				requireFindings(t, decodeFile(t, file, newDocument()), expected)
			})
		}
	}
}

func TestDecode_ConformanceCoversEveryCode(t *testing.T) {
	t.Parallel()

	codes := []opennfr.Code{
		opennfr.CodeSyntax, opennfr.CodeEmptyDocument, opennfr.CodeMultipleDocuments, opennfr.CodeDuplicateKey,
		opennfr.CodeAnchor, opennfr.CodeAlias, opennfr.CodeMergeKey, opennfr.CodeTimestamp,
		opennfr.CodeNonFiniteNumber, opennfr.CodeNonStringKey, opennfr.CodeNotAnObject,
		opennfr.CodeUnsupportedAPIVersion, opennfr.CodeWrongKind,
		opennfr.CodeUnknownField, opennfr.CodeMissingField, opennfr.CodeWrongType, opennfr.CodeNotAllowedValue,
		opennfr.CodeBadFormat, opennfr.CodeOutOfRange, opennfr.CodeForbiddenCombination,
		opennfr.CodeDuplicatePredicate, opennfr.CodeGuardTaken, opennfr.CodeDuplicateRequirement,
		opennfr.CodeDuplicatePredicateID, opennfr.CodeOutcomeMismatch, opennfr.CodeGuardConsequence,
		opennfr.CodeSetMismatch, opennfr.CodeRequirementMismatch, opennfr.CodeRunGuardMissing,
		opennfr.CodeRunGuardDiffers, opennfr.CodeRunGuardPaths,
	}

	files := glob(t, conformanceDir, "*", "invalid", "*.errors.json")
	files = append(files, glob(t, conformanceDir, "pair", "invalid", "*", "errors.json")...)

	seen := map[opennfr.Code]bool{}

	for _, file := range files {
		for _, expected := range readFindings(t, file) {
			seen[expected.Code] = true
		}
	}

	for _, code := range codes {
		if !seen[code] {
			t.Errorf("no conformance case expects %q", code)
		}

		delete(seen, code)
	}

	for code := range seen {
		t.Errorf("a conformance case expects the unknown code %q", code)
	}
}
