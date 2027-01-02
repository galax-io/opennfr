package opennfr_test

import (
	"encoding/binary"
	"encoding/json"
	"errors"
	"fmt"
	"path/filepath"
	"reflect"
	"regexp"
	"runtime"
	"slices"
	"strings"
	"testing"
	"testing/iotest"
	"unicode/utf16"

	opennfr "github.com/galax-io/opennfr/sdk/go"
)

const minimalSet = `apiVersion: opennfr.io/v1
kind: RequirementSet
metadata:
  name: checkout
spec:
  requirements:
    - name: checkout-is-fast
      selector: {loadtest.request.name: checkout}
      criteria:
        - {metric: loadtest.request.duration, aggregation: p95, op: lte, threshold: 800, unit: ms}
`

const (
	maxBytes  = 4 << 20
	maxValues = 200_000
)

func paddedSet(size int) string {
	return minimalSet + "#" + strings.Repeat("x", size-len(minimalSet)-2) + "\n"
}

func TestDecode_Examples(t *testing.T) {
	t.Parallel()

	kindLine := regexp.MustCompile(`(?m)^kind:\s*(\S+)`)
	kinds := documentKinds()

	files := glob(t, "..", "..", "examples", "*.yaml")
	if len(files) == 0 {
		t.Fatal("examples holds no document")
	}

	for _, file := range files {
		t.Run(filepath.Base(file), func(t *testing.T) {
			t.Parallel()

			match := kindLine.FindSubmatch(readFile(t, file))
			if match == nil {
				t.Fatal("no kind")
			}

			newDocument, ok := kinds[strings.ToLower(string(match[1]))]
			if !ok {
				t.Fatalf("unknown kind %s", match[1])
			}

			if err := decodeFile(t, file, newDocument()); err != nil {
				t.Errorf("Decode() = %v, want nil", err)
			}
		})
	}
}

func TestDecode_ValueLimit(t *testing.T) {
	t.Parallel()

	withValues := func(count int) string {
		var annotations strings.Builder

		annotations.WriteString("metadata:\n  name: checkout\n  annotations:\n")

		for i := range count - 19 {
			fmt.Fprintf(&annotations, "    k%d: v\n", i)
		}

		return strings.Replace(minimalSet, "metadata:\n  name: checkout\n", annotations.String(), 1)
	}
	asJSON := func(count int) string {
		return "[" + strings.Repeat("0,", count-2) + "0]"
	}
	over := []finding{{Code: opennfr.CodeTooLarge}}

	var set opennfr.RequirementSet
	if err := opennfr.Decode(strings.NewReader(withValues(maxValues)), &set); err != nil {
		t.Fatalf("Decode() of %d values = %v", maxValues, err)
	}

	for name, input := range map[string]string{"YAML": withValues(maxValues + 1), "JSON": asJSON(maxValues + 1)} {
		err := opennfr.Decode(strings.NewReader(input), &set)

		invalid, ok := errors.AsType[*opennfr.InvalidError](err)
		if !ok || len(invalid.Problems) != 1 || invalid.Problems[0].Code != over[0].Code {
			t.Errorf("Decode() of too many values in %s = %.200v, want %v", name, err, over)
		}
	}

	set.Metadata.Annotations["one more"] = "v"
	if err := set.Validate(); err != nil {
		t.Errorf("Validate() of a document built in code = %v, want no limit", err)
	}
}

func TestDecode_Values(t *testing.T) {
	t.Parallel()

	var set opennfr.RequirementSet
	if err := opennfr.Decode(strings.NewReader(minimalSet), &set); err != nil {
		t.Fatal(err)
	}

	want := opennfr.RequirementSet{
		Metadata: opennfr.Metadata{Name: "checkout"},
		Spec: opennfr.RequirementSetSpec{Requirements: []opennfr.Requirement{{
			Name:     "checkout-is-fast",
			Selector: opennfr.Selector{Attributes: map[string]any{"loadtest.request.name": "checkout"}},
			Criteria: []opennfr.Predicate{{
				Metric:      "loadtest.request.duration",
				Aggregation: "p95",
				Op:          opennfr.OpLTE,
				Threshold:   "800",
				Unit:        "ms",
			}},
		}}},
	}

	if !reflect.DeepEqual(set, want) {
		t.Errorf("Decode() gave %+v, want %+v", set, want)
	}
}

func TestDecode_Position(t *testing.T) {
	t.Parallel()

	tests := map[string]struct {
		input        string
		line, column int
	}{
		"YAML": {input: strings.Replace(minimalSet, "threshold: 800", "treshold: 800", 1), line: 10, column: 74},
		"JSON": {
			input: "{\n \"apiVersion\": \"opennfr.io/v1\", \"kind\": \"RequirementSet\",\n" +
				" \"metadata\": {\"name\": \"a\", \"displayName\": \"имя\", \"x\": 1}, \"spec\": {\"requirements\": [\n" +
				"  {\"name\": \"b\", \"selector\": {}, \"criteria\": [{\"metric\": \"loadtest.request.duration\",\n" +
				"   \"aggregation\": \"p95\", \"op\": \"lte\", \"threshold\": 1, \"unit\": \"ms\"}]}]}}",
			line: 3, column: 50,
		},
	}

	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			var set opennfr.RequirementSet

			err := opennfr.Decode(strings.NewReader(tt.input), &set)

			invalid, ok := errors.AsType[*opennfr.InvalidError](err)
			if !ok {
				t.Fatalf("error = %v, want *opennfr.InvalidError", err)
			}

			unknown := func(p opennfr.Problem) bool { return p.Code == opennfr.CodeUnknownField }

			found := slices.IndexFunc(invalid.Problems, unknown)
			if found < 0 {
				t.Fatalf("problems = %v, want an unknown field", invalid.Problems)
			}

			problem := invalid.Problems[found]
			if problem.Line != tt.line || problem.Column != tt.column || problem.Message == "" {
				t.Errorf("problem %+v: want line %d, column %d and a message", problem, tt.line, tt.column)
			}
		})
	}
}

func TestDecode_SizeLimit(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name string
		size int
		want []finding
	}{
		{name: "at the limit", size: maxBytes},
		{name: "one byte over", size: maxBytes + 1, want: []finding{{Code: opennfr.CodeTooLarge}}},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			var set opennfr.RequirementSet

			err := opennfr.Decode(strings.NewReader(paddedSet(tt.size)), &set)
			if tt.want == nil {
				if err != nil {
					t.Fatalf("Decode() = %v, want nil", err)
				}

				return
			}

			if got := findingsOf(t, err); !reflect.DeepEqual(got, tt.want) {
				t.Errorf("problems = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestDecode_ReadError(t *testing.T) {
	t.Parallel()

	broken := errors.New("broken pipe")

	var set opennfr.RequirementSet

	err := opennfr.Decode(iotest.ErrReader(broken), &set)
	if !errors.Is(err, broken) {
		t.Errorf("Decode() = %v, want the read error wrapped", err)
	}

	if _, ok := errors.AsType[*opennfr.InvalidError](err); ok {
		t.Error("a read error is not an invalid document")
	}
}

func TestDecode_KeepsDocumentOnError(t *testing.T) {
	t.Parallel()

	inputs := map[string]string{
		"schema": strings.Replace(minimalSet, "threshold: 800", "treshold: 800", 1),
		"rule": minimalSet +
			"        - {metric: loadtest.request.duration, aggregation: p95, op: lte, threshold: 900, unit: ms}\n",
	}

	for name, input := range inputs {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			set := opennfr.RequirementSet{Metadata: opennfr.Metadata{Name: "kept"}}
			if err := opennfr.Decode(strings.NewReader(input), &set); err == nil {
				t.Fatal("Decode() = nil, want an error")
			}

			if want := (opennfr.RequirementSet{Metadata: opennfr.Metadata{Name: "kept"}}); !reflect.DeepEqual(set, want) {
				t.Errorf("the document became %+v", set)
			}
		})
	}
}

func TestDecode_ReplacesDocument(t *testing.T) {
	t.Parallel()

	set := opennfr.RequirementSet{Metadata: opennfr.Metadata{Name: "old", DisplayName: "old"}}
	if err := opennfr.Decode(strings.NewReader(minimalSet), &set); err != nil {
		t.Fatal(err)
	}

	if set.Metadata.DisplayName != "" {
		t.Errorf("DisplayName = %q, want it gone", set.Metadata.DisplayName)
	}
}

func TestDecode_NilDocument(t *testing.T) {
	t.Parallel()

	documents := map[string]opennfr.Document{
		"nil":                nil,
		"nil requirementset": (*opennfr.RequirementSet)(nil),
		"nil report":         (*opennfr.EvaluationReport)(nil),
	}

	for name, doc := range documents {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			if err := opennfr.Decode(strings.NewReader(minimalSet), doc); err == nil {
				t.Error("Decode() = nil, want an error")
			}
		})
	}
}

func TestRequirementSet_UnmarshalJSON(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name  string
		input string
		want  []finding
	}{
		{
			name:  "valid",
			input: string(readFile(t, filepath.Join(conformanceDir, "requirementset", "valid", "json-escapes.json"))),
		},
		{name: "null", input: `null`, want: []finding{{Code: opennfr.CodeNotAnObject}}},
		{
			name:  "duplicate key",
			input: `{"apiVersion":"opennfr.io/v1","apiVersion":"opennfr.io/v1"}`,
			want:  []finding{{Code: opennfr.CodeDuplicateKey, Path: "/apiVersion"}},
		},
		{
			name:  "wrong kind",
			input: `{"apiVersion":"opennfr.io/v1","kind":"EvaluationReport"}`,
			want:  []finding{{Code: opennfr.CodeWrongKind, Path: "/kind"}},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			var set opennfr.RequirementSet

			err := json.Unmarshal([]byte(tt.input), &set)
			if tt.want == nil {
				if err != nil {
					t.Fatalf("Unmarshal() = %v, want nil", err)
				}

				if set.Metadata.Name == "" {
					t.Error("nothing was read")
				}

				return
			}

			if got := findingsOf(t, err); !reflect.DeepEqual(got, tt.want) {
				t.Errorf("problems = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestDecode_NumberForms(t *testing.T) {
	t.Parallel()

	tests := map[string]json.Number{
		"800":                            "800",
		"8e2":                            "8e2",
		"0.1000000000000000000001":       "0.1000000000000000000001",
		"123456789012345678901234567890": "123456789012345678901234567890",
		"1e308":                          "1e308",
		"0x1F":                           "31",
		"0o17":                           "15",
		"1_000":                          "1000",
		".5":                             "0.5",
		"+5":                             "5",
		"1e-400":                         "1e-400",
		"9_007_199_254_740_993.5":        "9007199254740993.5",
		".1000000000000000000001":        "0.1000000000000000000001",
		"-.1000000000000000000001":       "-0.1000000000000000000001",
		"010":                            "10",
		"0500":                           "500",
		"-017":                           "-17",
		"+007":                           "7",
		"00":                             "0",
		"0_10":                           "10",
		"!!int 010":                      "10",
		"!!int 0_500":                    "500",
		"010.5":                          "10.5",
		"-00.5":                          "-0.5",
		"00e2":                           "0e2",
	}

	for written, want := range tests {
		t.Run(written, func(t *testing.T) {
			t.Parallel()

			input := strings.Replace(minimalSet, "threshold: 800", "threshold: "+written, 1)

			var set opennfr.RequirementSet
			if err := opennfr.Decode(strings.NewReader(input), &set); err != nil {
				t.Fatalf("Decode() = %v", err)
			}

			if got := set.Spec.Requirements[0].Criteria[0].Threshold; got != want {
				t.Errorf("Threshold = %q, want %q", got, want)
			}
		})
	}
}

func TestDecode_Refused(t *testing.T) {
	t.Parallel()

	threshold := func(written string) string {
		return strings.Replace(minimalSet, "threshold: 800", "threshold: "+written, 1)
	}

	const at = "/spec/requirements/0/criteria/0/threshold"

	tests := []struct {
		name  string
		input string
		code  opennfr.Code
		path  string
	}{
		{name: "quoted number", input: threshold(`"800"`), code: opennfr.CodeWrongType, path: at},
		{name: "tagged string", input: threshold("!!str 800"), code: opennfr.CodeWrongType, path: at},
		{name: "quoted big number", input: threshold(`'1e999'`), code: opennfr.CodeWrongType, path: at},
		{name: "not the tagged integer", input: threshold("!!int abc"), code: opennfr.CodeSyntax, path: at},
		{name: "not the tagged boolean", input: threshold("!!bool x"), code: opennfr.CodeSyntax, path: at},
		{name: "tagged integer with a space", input: threshold(`!!int "800 "`), code: opennfr.CodeSyntax, path: at},
		{name: "tagged float with a newline", input: threshold(`!!float "800\n"`), code: opennfr.CodeSyntax, path: at},
		{name: "not UTF-8 in JSON", input: "{\"a\":\"\xff\"}", code: opennfr.CodeSyntax},
		{name: "not UTF-8 in YAML", input: "a: \xff\n", code: opennfr.CodeSyntax},
		{name: "two JSON values", input: "{}{}", code: opennfr.CodeSyntax},
		{name: "only a document marker", input: "---\n", code: opennfr.CodeNotAnObject},
		{name: "broken second document", input: "a: 1\n---\nb: [", code: opennfr.CodeSyntax},
		{
			name:  "JSON nested too deeply",
			input: strings.Repeat("[", 100) + strings.Repeat("]", 100),
			code:  opennfr.CodeTooLarge,
			path:  strings.Repeat("/0", 64),
		},
		{
			name:  "YAML nested too deeply",
			input: "a: " + strings.Repeat("[", 100) + strings.Repeat("]", 100),
			code:  opennfr.CodeTooLarge,
			path:  "/a" + strings.Repeat("/0", 63),
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			var set opennfr.RequirementSet

			err := opennfr.Decode(strings.NewReader(tt.input), &set)

			want := []finding{{Code: tt.code, Path: tt.path}}
			if got := findingsOf(t, err); !reflect.DeepEqual(got, want) {
				t.Errorf("problems = %v, want %v\nerror: %v", got, want, err)
			}
		})
	}
}

func TestDecode_NotInTheGate(t *testing.T) {
	t.Parallel()

	threshold := func(written string) string {
		return strings.Replace(minimalSet, "threshold: 800", "threshold: "+written, 1)
	}
	selector := func(written string) string {
		return strings.Replace(minimalSet, "loadtest.request.name: checkout", written, 1)
	}

	const (
		at = "/spec/requirements/0/criteria/0/threshold"
		in = "/spec/requirements/0/selector/"
	)

	longKey := strings.Repeat("k", 1025)

	tests := []struct {
		name  string
		input string
		want  []finding
	}{
		{name: "overflows a float", input: threshold("!!float 1e400"), want: []finding{{opennfr.CodeNonFiniteNumber, at}}},
		{name: "overflows the schema library", input: threshold("!!float 1e1000001"), want: []finding{{opennfr.CodeNonFiniteNumber, at}}},
		{name: "too large to be a number in YAML", input: threshold("1e400"), want: []finding{{opennfr.CodeWrongType, at}}},
		{name: "timestamp tag on an object", input: selector("x: !!timestamp {a: 1}"), want: []finding{{opennfr.CodeTimestamp, in + "x"}}},
		{name: "timestamp tag on a list", input: selector("x: !!timestamp [1]"), want: []finding{{opennfr.CodeTimestamp, in + "x"}}},
		{name: "merge tag on an object", input: selector("x: !!merge {a: 1}"), want: []finding{{opennfr.CodeMergeKey, in + "x"}}},
		{name: "tag directive", input: "%TAG !e! tag:example.com,2000:\n---\na: !e!x 1\n", want: []finding{{opennfr.CodeSyntax, ""}}},
		{name: "tag directive after a document", input: "a: 1\n%TAG !e! tag:x,2000:\n---\nb: 2\n", want: []finding{{opennfr.CodeSyntax, ""}}},
		{name: "tag directive after a line separator", input: "a: 1\u2028%TAG !e! tag:x,2000:\u2028---\u2028b: 2\n", want: []finding{{opennfr.CodeSyntax, ""}}},
		{name: "tag directive in UTF-16", input: utf16LE("%TAG !e! tag:x,2000:\n---\na: !e!x 1\n"), want: []finding{{opennfr.CodeSyntax, ""}}},
		{name: "half a UTF-16 unit", input: utf16LE("a: 1") + "x", want: []finding{{opennfr.CodeSyntax, ""}}},
		{name: "exponent too small", input: threshold("1e-1000001"), want: []finding{{opennfr.CodeTooLarge, at}}},
		{name: "number too long", input: threshold("0." + strings.Repeat("7", 1000)), want: []finding{{opennfr.CodeTooLarge, at}}},
		{name: "boolean written as a number", input: selector("x: !!bool 1"), want: []finding{{opennfr.CodeSyntax, in + "x"}}},
		{name: "integer with a fraction", input: threshold("!!int 1.5"), want: []finding{{opennfr.CodeSyntax, at}}},
		{name: "merge mark as a value", input: selector("x: <<"), want: []finding{{opennfr.CodeMergeKey, in + "x"}}},
		{name: "merge key in JSON", input: `{"<<": 1}`, want: []finding{{opennfr.CodeMergeKey, "/<<"}}},
		{name: "number key beside its text", input: "{1: a, \"1\": b}", want: []finding{{opennfr.CodeNonStringKey, "/1"}}},
		{name: "alias as a key", input: "a: &a x\n*a : 1\n", want: []finding{{opennfr.CodeAlias, "/a"}, {opennfr.CodeAnchor, "/a"}}},
		{name: "date as a key", input: "2026-01-01: 1\n", want: []finding{{opennfr.CodeTimestamp, "/2026-01-01"}}},
		{name: "merge key in YAML", input: "<<: {a: 1}\n", want: []finding{{opennfr.CodeMergeKey, "/<<"}}},
		{name: "plus before a minus", input: threshold("!!int +-5"), want: []finding{{opennfr.CodeSyntax, at}}},
		{name: "key too long", input: `{"` + longKey + `": 1}`, want: []finding{{opennfr.CodeTooLarge, ""}}},
		{name: "key too long in YAML", input: "? " + longKey + "\n: 1\n", want: []finding{{opennfr.CodeTooLarge, ""}}},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			var set opennfr.RequirementSet

			err := opennfr.Decode(strings.NewReader(tt.input), &set)
			if got := findingsOf(t, err); !reflect.DeepEqual(got, tt.want) {
				t.Errorf("problems = %v, want %v\nerror: %v", got, tt.want, err)
			}
		})
	}
}

func utf16LE(text string) string {
	out := []byte{0xff, 0xfe}
	for _, unit := range utf16.Encode([]rune(text)) {
		out = binary.LittleEndian.AppendUint16(out, unit)
	}

	return string(out)
}

func TestDecode_ReadAsTheGateReadsIt(t *testing.T) {
	t.Parallel()

	tests := map[string]string{
		"UTF-16":                       utf16LE(minimalSet),
		"an overflowing plain string":  strings.Replace(minimalSet, "name: checkout\n", "name: checkout\n  displayName: 1e999\n", 1),
		"a percent sign inside a line": strings.Replace(minimalSet, "name: checkout\n", "name: checkout\n  displayName: 5%TAG\n", 1),
		"a YAML version directive":     "%YAML 1.1\n---\n" + minimalSet,
	}

	for name, input := range tests {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			var set opennfr.RequirementSet
			if err := opennfr.Decode(strings.NewReader(input), &set); err != nil {
				t.Fatalf("Decode() = %v", err)
			}

			if set.Metadata.Name != "checkout" {
				t.Errorf("Name = %q", set.Metadata.Name)
			}
		})
	}
}

//nolint:paralleltest // it measures what the process allocates
func TestDecode_MemoryOfATagDirective(t *testing.T) {
	input := "%TAG !e! tag:" + strings.Repeat("p", 60_000) + ",2000:\n---\na: [" + strings.Repeat("!e!x 1, ", 2_000) + "]\n"

	var (
		before, after runtime.MemStats
		set           opennfr.RequirementSet
	)

	runtime.ReadMemStats(&before)

	err := opennfr.Decode(strings.NewReader(input), &set)

	runtime.ReadMemStats(&after)

	if err == nil {
		t.Error("Decode() = nil, want an error")
	}

	if allocated := after.TotalAlloc - before.TotalAlloc; allocated > 20<<20 {
		t.Errorf("Decode() allocated %d MiB of %d KiB of input", allocated>>20, len(input)>>10)
	}
}

func TestDecode_Comments(t *testing.T) {
	t.Parallel()

	nested := strings.Repeat("- ", 9_999) + "x\n" + strings.Repeat("#\n #\n", 750_000)
	tooLarge := []finding{{Code: opennfr.CodeTooLarge}}

	tests := map[string]struct {
		input string
		want  []finding
	}{
		"as many as a document may hold": {input: minimalSet + strings.Repeat("# note\n", 10_000)},
		"one more":                       {input: minimalSet + strings.Repeat("# note\n", 10_001), want: tooLarge},
		"under deep nesting":             {input: nested, want: tooLarge},
		"in UTF-16":                      {input: utf16LE(minimalSet + strings.Repeat("#\n", 10_001)), want: tooLarge},
		"in JSON text": {
			input: `{"apiVersion":"opennfr.io/v1","kind":"RequirementSet","metadata":{"name":"probe","annotations":{"a":"` +
				strings.Repeat("#", 20_000) + `"}},"spec":{"requirements":[{"name":"checkout","selector":{},"criteria":` +
				`[{"metric":"m","aggregation":"max","op":"lte","threshold":1,"unit":"ms"}]}]}}`,
		},
	}

	for name, test := range tests {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			var set opennfr.RequirementSet

			err := opennfr.Decode(strings.NewReader(test.input), &set)

			if test.want == nil {
				if err != nil {
					t.Fatalf("Decode() = %v", err)
				}

				return
			}

			if got := findingsOf(t, err); !reflect.DeepEqual(got, test.want) {
				t.Errorf("Decode() problems = %v, want %v", got, test.want)
			}
		})
	}
}

func TestUnmarshalJSON_NilDocument(t *testing.T) {
	t.Parallel()

	var (
		set      *opennfr.RequirementSet
		report   *opennfr.EvaluationReport
		selector *opennfr.Selector
	)

	for name, unmarshal := range map[string]func([]byte) error{
		"set": set.UnmarshalJSON, "report": report.UnmarshalJSON, "selector": selector.UnmarshalJSON,
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			if err := unmarshal([]byte("{}")); err == nil {
				t.Error("UnmarshalJSON() = nil, want an error")
			}
		})
	}
}

func TestSelector_UnmarshalJSON_Null(t *testing.T) {
	t.Parallel()

	selector := opennfr.Selector{Attributes: map[string]any{"a": "b"}}
	if err := json.Unmarshal([]byte("null"), &selector); err != nil {
		t.Fatal(err)
	}

	if len(selector.Attributes) != 1 {
		t.Errorf("selector = %+v, want it unchanged", selector)
	}
}

func TestDecode_ExtremeNumberInAReport(t *testing.T) {
	t.Parallel()

	input := `{"apiVersion":"opennfr.io/v1","kind":"EvaluationReport","spec":{"evaluator":{"relativeError":1e1000001}}}`
	want := []finding{{opennfr.CodeNonFiniteNumber, "/spec/evaluator/relativeError"}}

	var report opennfr.EvaluationReport

	if got := findingsOf(t, opennfr.Decode(strings.NewReader(input), &report)); !reflect.DeepEqual(got, want) {
		t.Errorf("Decode() problems = %v, want %v", got, want)
	}

	if got := findingsOf(t, json.Unmarshal([]byte(input), &report)); !reflect.DeepEqual(got, want) {
		t.Errorf("json.Unmarshal() problems = %v, want %v", got, want)
	}
}

func TestDecode_ProblemsAreBounded(t *testing.T) {
	t.Parallel()

	fields := make([]string, 300)
	repeated := make([]string, 300)

	for i := range fields {
		fields[i] = fmt.Sprintf(`"x%03d": 1`, i)
		repeated[i] = `"a": 1`
	}

	tests := map[string]string{
		"unknown fields":  `{"apiVersion":"opennfr.io/v1","kind":"RequirementSet",` + strings.Join(fields, ",") + "}",
		"repeated keys":   "{" + strings.Join(repeated, ",") + "}",
		"aliases in YAML": "a: &a 1\nb: [" + strings.Repeat("*a, ", 300) + "]\n",
	}

	for name, input := range tests {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			var set opennfr.RequirementSet

			err := opennfr.Decode(strings.NewReader(input), &set)
			if got := len(findingsOf(t, err)); got != 100 {
				t.Errorf("Decode() gave %d problems, want 100", got)
			}
		})
	}
}

//nolint:paralleltest // it measures what the process allocates
func TestDecode_MemoryOfLongPaths(t *testing.T) {
	key := strings.Repeat("k", 1000)
	input := strings.Repeat(`{"`+key+`":`, 60) + "[" + strings.Repeat("0,", 20_000) + "0]" + strings.Repeat("}", 60)

	for name, text := range map[string]string{"JSON": input, "YAML": "#\n" + input} {
		var (
			before, after runtime.MemStats
			set           opennfr.RequirementSet
		)

		runtime.ReadMemStats(&before)

		err := opennfr.Decode(strings.NewReader(text), &set)

		runtime.ReadMemStats(&after)

		if err == nil {
			t.Errorf("%s: Decode() = nil, want an error", name)
		}

		const limit = 100 << 20
		if allocated := after.TotalAlloc - before.TotalAlloc; allocated > limit {
			t.Errorf("%s: Decode() allocated %d MiB of %d KiB of input", name, allocated>>20, len(text)>>10)
		}
	}
}

func TestRequirementSet_UnmarshalJSON_NotJSON(t *testing.T) {
	t.Parallel()

	var set opennfr.RequirementSet

	want := []finding{{Code: opennfr.CodeSyntax}}
	if got := findingsOf(t, set.UnmarshalJSON([]byte(minimalSet))); !reflect.DeepEqual(got, want) {
		t.Errorf("problems = %v, want %v", got, want)
	}
}
