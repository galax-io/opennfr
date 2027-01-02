package opennfr_test

import (
	"os"
	"path/filepath"
	"slices"
	"testing"
)

func TestSchema_CopiesEqualTheRepository(t *testing.T) {
	t.Parallel()

	names := []string{"evaluationreport.schema.json", "requirementset.schema.json"}

	entries, err := os.ReadDir("schema")
	if err != nil {
		t.Fatal(err)
	}

	held := make([]string, 0, len(entries))
	for _, entry := range entries {
		held = append(held, entry.Name())
	}

	if !slices.Equal(held, names) {
		t.Fatalf("schema holds %v, want %v", held, names)
	}

	for _, name := range names {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			source := readFile(t, filepath.Join("..", "..", "schema", "opennfr.io", "v1", name))
			if copied := readFile(t, filepath.Join("schema", name)); string(copied) != string(source) {
				t.Errorf("schema/%s differs from the schema of the repository: copy it again", name)
			}
		})
	}
}
