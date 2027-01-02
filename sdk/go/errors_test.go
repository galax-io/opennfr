package opennfr_test

import (
	"testing"

	opennfr "github.com/galax-io/opennfr/sdk/go"
)

func TestInvalidError_Error(t *testing.T) {
	t.Parallel()

	tests := map[string]struct {
		problems []opennfr.Problem
		want     string
	}{
		"nothing": {want: "opennfr: invalid document"},
		"one for the whole document": {
			problems: []opennfr.Problem{{Code: opennfr.CodeEmptyDocument}},
			want:     "opennfr: invalid document: empty-document",
		},
		"several": {
			problems: []opennfr.Problem{
				{Code: opennfr.CodeUnknownField, Path: "/spec/x", Line: 7, Column: 3, Message: "the field is not known here"},
				{Code: opennfr.CodeMissingField, Path: "/spec/y"},
			},
			want: "opennfr: invalid document: unknown-field at /spec/x (line 7): the field is not known here (and 1 more)",
		},
	}

	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			err := &opennfr.InvalidError{Problems: tt.problems}
			if got := err.Error(); got != tt.want {
				t.Errorf("Error() = %q, want %q", got, tt.want)
			}
		})
	}
}
