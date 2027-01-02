package opennfr_test

import (
	"bytes"
	"errors"
	"os"
	"path/filepath"
	"reflect"
	"testing"

	opennfr "github.com/galax-io/opennfr/sdk/go"
)

func FuzzDecode(f *testing.F) {
	f.Add([]byte(minimalSet))
	f.Add([]byte("{\"apiVersion\":\"opennfr.io/v1\",\"kind\":\"RequirementSet\"}"))
	f.Add([]byte("a: &a [*a]\n<<: *a\n"))
	f.Add([]byte("? [a]\n: .nan\n2026-01-01: !!binary x\n"))
	f.Add([]byte("---\n---\n"))
	f.Add([]byte("%TAG !e! tag:x,2000:\n---\na: !e!x 1\n"))
	f.Add([]byte("- - - x\n#\n #\nb: [010, -00.5, 0_10]\n"))
	f.Add([]byte("a: !!merge {b: !!timestamp [.5, -.5, 1e999, !!int _-5]}\n"))
	f.Add([]byte("\xff\xfea\x00:\x00 \x001\x00"))
	f.Add([]byte(`{"metadata":{"annotations":{"<<":"v"}},"spec":{"evaluator":{"relativeError":1e1000001}}}`))

	seeds, err := filepath.Glob(filepath.Join(conformanceDir, "*", "*", "*.yaml"))
	if err != nil || len(seeds) == 0 {
		f.Fatalf("seeds = %d, %v", len(seeds), err)
	}

	for _, seed := range seeds {
		data, err := os.ReadFile(filepath.Clean(seed))
		if err != nil {
			f.Fatal(err)
		}

		f.Add(data)
	}

	f.Fuzz(func(t *testing.T, input []byte) {
		for _, newDocument := range documentKinds() {
			doc := newDocument()

			err := opennfr.Decode(bytes.NewReader(input), doc)
			if err == nil {
				var out bytes.Buffer
				if err := opennfr.Encode(&out, doc); err != nil {
					t.Fatalf("an accepted document cannot be written: %v", err)
				}

				again := newDocument()
				if err := opennfr.Decode(&out, again); err != nil {
					t.Fatalf("a written document cannot be read: %v", err)
				}

				if !reflect.DeepEqual(doc, again) {
					t.Fatalf("read %+v, wrote %+v", doc, again)
				}

				continue
			}

			invalid, ok := errors.AsType[*opennfr.InvalidError](err)
			if !ok || len(invalid.Problems) == 0 {
				t.Fatalf("error = %v, want *opennfr.InvalidError with problems", err)
			}
		}
	})
}
