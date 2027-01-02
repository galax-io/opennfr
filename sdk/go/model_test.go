package opennfr_test

import (
	"encoding/json"
	"reflect"
	"testing"

	opennfr "github.com/galax-io/opennfr/sdk/go"
)

func TestSelector_UnmarshalJSON(t *testing.T) {
	t.Parallel()

	var selector opennfr.Selector
	if err := json.Unmarshal([]byte(`{"loadtest.group.name":["A","B"],"retried":true,"attempt":2}`), &selector); err != nil {
		t.Fatal(err)
	}

	want := opennfr.Selector{
		Groups:     []string{"A", "B"},
		Attributes: map[string]any{"retried": true, "attempt": json.Number("2")},
	}
	if !reflect.DeepEqual(selector, want) {
		t.Errorf("Unmarshal() gave %+v, want %+v", selector, want)
	}

	for _, input := range []string{`[]`, `{"loadtest.group.name":"A"}`, `{"loadtest.group.name":[1]}`} {
		kept := want
		if err := json.Unmarshal([]byte(input), &kept); err == nil || !reflect.DeepEqual(kept, want) {
			t.Errorf("Unmarshal(%s) = %v, want an error and the selector kept", input, err)
		}
	}
}
