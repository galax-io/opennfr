package opennfr_test

import (
	"bytes"
	"encoding/json"
	"errors"
	"path/filepath"
	"reflect"
	"strconv"
	"strings"
	"testing"

	opennfr "github.com/galax-io/opennfr/sdk/go"
)

type brokenWriter struct{ err error }

func (w brokenWriter) Write([]byte) (int, error) { return 0, w.err }

func encodeToString(t *testing.T, doc opennfr.Document) string {
	t.Helper()

	var out bytes.Buffer
	if err := opennfr.Encode(&out, doc); err != nil {
		t.Fatalf("Encode() = %v", err)
	}

	return out.String()
}

func requireRoundTrip(t *testing.T, doc opennfr.Document, empty func() opennfr.Document) {
	t.Helper()

	written := encodeToString(t, doc)

	fromYAML := empty()
	if err := opennfr.Decode(strings.NewReader(written), fromYAML); err != nil {
		t.Fatalf("Decode() of the written YAML = %v\n%s", err, written)
	}

	if !reflect.DeepEqual(fromYAML, doc) {
		t.Errorf("YAML round trip gave %+v, want %+v\n%s", fromYAML, doc, written)
	}

	data, err := json.Marshal(doc)
	if err != nil {
		t.Fatalf("Marshal() = %v", err)
	}

	fromJSON := empty()
	if err := json.Unmarshal(data, fromJSON); err != nil {
		t.Fatalf("Unmarshal() of the written JSON = %v\n%s", err, data)
	}

	if !reflect.DeepEqual(fromJSON, doc) {
		t.Errorf("JSON round trip gave %+v, want %+v\n%s", fromJSON, doc, data)
	}
}

func TestEncode_WhatDecodeDoesNotRead(t *testing.T) {
	t.Parallel()

	large := validSet()
	large.Metadata.Annotations = map[string]string{}

	for i := range 5_000 {
		large.Metadata.Annotations["a"+strconv.Itoa(i)] = strings.Repeat("x", 900)
	}

	many := validSet()
	many.Metadata.Annotations = map[string]string{}

	for i := range 200_000 {
		many.Metadata.Annotations["a"+strconv.Itoa(i)] = ""
	}

	hashes := validSet()
	hashes.Metadata.Annotations = map[string]string{"a": strings.Repeat("#", 10_001)}

	for name, set := range map[string]*opennfr.RequirementSet{
		"too many bytes": large, "too many values": many, "too many number signs": hashes,
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			var out bytes.Buffer

			want := []finding{{Code: opennfr.CodeTooLarge}}
			if got := findingsOf(t, opennfr.Encode(&out, set)); !reflect.DeepEqual(got, want) {
				t.Errorf("Encode() problems = %v, want %v", got, want)
			}

			if out.Len() > 0 {
				t.Errorf("Encode() wrote %d bytes", out.Len())
			}
		})
	}
}

func TestEncode_RoundTrip(t *testing.T) {
	t.Parallel()

	kinds := documentKinds()
	files := map[string]string{}

	for kind := range kinds {
		for _, file := range caseFiles(t, kind, "valid") {
			files[file] = kind
		}
	}

	for _, dir := range glob(t, conformanceDir, "pair", "valid", "*") {
		files[filepath.Join(dir, "set.yaml")] = "requirementset"
		files[filepath.Join(dir, "report.yaml")] = "evaluationreport"
	}

	for file, kind := range files {
		t.Run(strings.TrimPrefix(filepath.ToSlash(file), conformanceDir+"/"), func(t *testing.T) {
			t.Parallel()

			doc := kinds[kind]()
			if err := decodeFile(t, file, doc); err != nil {
				t.Fatal(err)
			}

			requireRoundTrip(t, doc, kinds[kind])
		})
	}
}

func TestEncode_ValuesLookingLikeOtherTypes(t *testing.T) {
	t.Parallel()

	values := []string{
		"2026-12-21", "2026-12-21T10:00:00Z", "5", "-1.5", "1e3", "0x1F", "0o7", "1_000", "1:20",
		"true", "false", "yes", "no", "on", "off", "y", "n", "null", "Null", "~", ".nan", ".inf", "-.Inf",
		"<<", "&a", "*a", "!!binary", "- x", "? x", "{a}", "[a]", "a: b", "a #b", "# c", "---", "...",
		" padded ", "line\nbreak", "tab\tinside", "quo\"te", "ap'ostrophe", "юникод", "\u2028", "\ufeff", "1e999", "-1E+999",
	}

	for _, value := range values {
		t.Run(value, func(t *testing.T) {
			t.Parallel()

			set := validSet()
			set.Metadata.DisplayName = value
			set.Metadata.Annotations = map[string]string{"note": value}
			set.Spec.Requirements[0].Selector.Attributes["loadtest.request.name"] = value
			set.Spec.Requirements[0].Selector.Groups = []string{value}

			requireRoundTrip(t, set, documentKinds()["requirementset"])
		})
	}
}

func TestEncode_KeepsNumbersAndEmptyValues(t *testing.T) {
	t.Parallel()

	set := validSet()
	set.Metadata.Annotations = map[string]string{}
	set.Spec.Requirements[0].Selector.Attributes = map[string]any{
		"retried": true,
		"attempt": json.Number("9007199254740993"),
		"share":   json.Number("0.1000000000000000000001"),
	}

	for _, threshold := range []json.Number{"123456789012345678901234567890", "1e308", "8E+2"} {
		set.Spec.Requirements[0].Criteria[0].Threshold = threshold
		requireRoundTrip(t, set, documentKinds()["requirementset"])
	}
}

func TestEncode_Layout(t *testing.T) {
	t.Parallel()

	want := `apiVersion: opennfr.io/v1
kind: RequirementSet
metadata:
  name: checkout
spec:
  requirements:
    - name: checkout-is-fast
      selector:
        loadtest.request.name: checkout
      criteria:
        - metric: loadtest.request.duration
          aggregation: p95
          op: lte
          threshold: 800
          unit: ms
`

	if got := encodeToString(t, validSet()); got != want {
		t.Errorf("Encode() wrote\n%s\nwant\n%s", got, want)
	}
}

func TestEncode_QuotesWhatYAML11ReadsOtherwise(t *testing.T) {
	t.Parallel()

	for _, value := range []string{"yes", "off", "1:20", "190:20:30", "1e999", "<<"} {
		set := validSet()
		set.Metadata.DisplayName = value

		if written := encodeToString(t, set); !strings.Contains(written, `displayName: "`+value+`"`) {
			t.Errorf("Encode() wrote %q without quotes:\n%s", value, written)
		}
	}
}

func TestEncode_InvalidWritesNothing(t *testing.T) {
	t.Parallel()

	set := validSet()
	set.Metadata.Name = ""

	var out bytes.Buffer

	err := opennfr.Encode(&out, set)
	if _, ok := errors.AsType[*opennfr.InvalidError](err); !ok {
		t.Errorf("Encode() = %v, want *opennfr.InvalidError", err)
	}

	if out.Len() != 0 {
		t.Errorf("Encode() wrote %q", out.String())
	}

	documents := map[string]any{
		"pointer": set,
		"value":   *set,
		"nested":  struct{ Set opennfr.RequirementSet }{Set: *set},
		"report":  opennfr.EvaluationReport{},
	}

	for name, doc := range documents {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			data, err := json.Marshal(doc)
			if _, ok := errors.AsType[*opennfr.InvalidError](err); !ok {
				t.Errorf("Marshal() = %s, %v, want *opennfr.InvalidError", data, err)
			}
		})
	}
}

func TestEncode_WriteError(t *testing.T) {
	t.Parallel()

	full := errors.New("disk full")

	if err := opennfr.Encode(brokenWriter{err: full}, validSet()); !errors.Is(err, full) {
		t.Errorf("Encode() = %v, want the write error wrapped", err)
	}
}

func TestEncode_NilDocument(t *testing.T) {
	t.Parallel()

	documents := map[string]opennfr.Document{
		"nil":                nil,
		"nil requirementset": (*opennfr.RequirementSet)(nil),
		"nil report":         (*opennfr.EvaluationReport)(nil),
	}

	for name, doc := range documents {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			var out bytes.Buffer
			if err := opennfr.Encode(&out, doc); err == nil || out.Len() != 0 {
				t.Errorf("Encode() = %v and wrote %q, want an error and nothing", err, out.String())
			}
		})
	}
}
