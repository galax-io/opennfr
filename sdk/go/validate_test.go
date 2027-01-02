package opennfr_test

import (
	"encoding/json"
	"math"
	"reflect"
	"slices"
	"testing"

	opennfr "github.com/galax-io/opennfr/sdk/go"
)

func validSet() *opennfr.RequirementSet {
	return &opennfr.RequirementSet{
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
}

func TestRequirementSet_Validate(t *testing.T) {
	t.Parallel()

	const selector = "/spec/requirements/0/selector"

	tests := []struct {
		name   string
		change func(set *opennfr.RequirementSet)
		want   []finding
	}{
		{name: "built in code", change: func(*opennfr.RequirementSet) {}},
		{
			name: "attributes of Go number types",
			change: func(set *opennfr.RequirementSet) {
				set.Spec.Requirements[0].Selector.Attributes = map[string]any{"attempt": 2, "share": 0.5}
			},
		},
		{
			name: "empty selector",
			change: func(set *opennfr.RequirementSet) {
				set.Spec.Requirements[0].Selector = opennfr.Selector{}
			},
		},
		{
			name:   "no requirements",
			change: func(set *opennfr.RequirementSet) { set.Spec.Requirements = nil },
			want:   []finding{{Code: opennfr.CodeMissingField, Path: "/spec/requirements"}},
		},
		{
			name:   "empty requirements",
			change: func(set *opennfr.RequirementSet) { set.Spec.Requirements = []opennfr.Requirement{} },
			want:   []finding{{Code: opennfr.CodeOutOfRange, Path: "/spec/requirements"}},
		},
		{
			name: "attribute of another type",
			change: func(set *opennfr.RequirementSet) {
				set.Spec.Requirements[0].Selector.Attributes["ids"] = []int{1}
			},
			want: []finding{{Code: opennfr.CodeWrongType, Path: selector + "/ids"}},
		},
		{
			name: "attribute that is not a finite number",
			change: func(set *opennfr.RequirementSet) {
				set.Spec.Requirements[0].Selector.Attributes["share"] = math.NaN()
			},
			want: []finding{{Code: opennfr.CodeNonFiniteNumber, Path: selector + "/share"}},
		},
		{
			name: "threshold that is not a number",
			change: func(set *opennfr.RequirementSet) {
				set.Spec.Requirements[0].Criteria[0].Threshold = "fast"
			},
			want: []finding{{Code: opennfr.CodeWrongType, Path: "/spec/requirements/0/criteria/0/threshold"}},
		},
		{
			name: "groups given twice",
			change: func(set *opennfr.RequirementSet) {
				set.Spec.Requirements[0].Selector = opennfr.Selector{
					Groups:     []string{"Checkout"},
					Attributes: map[string]any{"loadtest.group.name": []string{"Pay"}},
				}
			},
			want: []finding{{Code: opennfr.CodeForbiddenCombination}},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			set := validSet()
			tt.change(set)

			err := set.Validate()
			if tt.want == nil {
				if err != nil {
					t.Fatalf("Validate() = %v, want nil", err)
				}

				return
			}

			if got := findingsOf(t, err); !reflect.DeepEqual(got, tt.want) {
				t.Errorf("problems = %v, want %v\nerror: %v", got, tt.want, err)
			}
		})
	}
}

func TestEvaluationReport_Validate_ViolatedGuard(t *testing.T) {
	t.Parallel()

	tests := map[string]struct {
		outcome opennfr.Outcome
		reason  opennfr.Reason
	}{
		"requirement passes":           {outcome: opennfr.OutcomePass},
		"requirement without reason":   {outcome: opennfr.OutcomeNotAssertable},
		"requirement with another one": {outcome: opennfr.OutcomeNotAssertable, reason: opennfr.ReasonNoData},
	}

	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			var report opennfr.EvaluationReport
			if err := decodeFile(t, "../../conformance/evaluationreport/valid/violated-guard.yaml", &report); err != nil {
				t.Fatal(err)
			}

			report.Spec.Requirements[0].Outcome = tt.outcome
			report.Spec.Requirements[0].Reason = tt.reason
			report.Spec.Outcome = tt.outcome

			got := findingsOf(t, report.Validate())
			want := finding{Code: opennfr.CodeGuardConsequence, Path: "/spec/requirements/0"}

			if !slices.Contains(got, want) {
				t.Errorf("problems = %v, want %v among them", got, want)
			}
		})
	}
}

func TestRequirementSet_Validate_EveryProblem(t *testing.T) {
	t.Parallel()

	set := validSet()
	set.Spec.Requirements[0].Selector.Attributes = map[string]any{"a": []int{1}, "b": []int{2}}

	want := []finding{
		{Code: opennfr.CodeWrongType, Path: "/spec/requirements/0/selector/a"},
		{Code: opennfr.CodeWrongType, Path: "/spec/requirements/0/selector/b"},
	}
	if got := findingsOf(t, set.Validate()); !reflect.DeepEqual(got, want) {
		t.Errorf("problems = %v, want %v", got, want)
	}
}

func TestRequirementSet_Validate_BadNumbers(t *testing.T) {
	t.Parallel()

	set := validSet()
	set.Spec.Requirements[0].Criteria[0].Threshold = "fast"
	set.Spec.Requirements[0].Selector.Attributes["x"] = json.Number("NaN")

	want := []finding{
		{Code: opennfr.CodeNonFiniteNumber, Path: "/spec/requirements/0/selector/x"},
		{Code: opennfr.CodeWrongType, Path: "/spec/requirements/0/criteria/0/threshold"},
	}
	if got := findingsOf(t, set.Validate()); !reflect.DeepEqual(got, want) && !reflect.DeepEqual(got, []finding{want[1], want[0]}) {
		t.Errorf("problems = %v, want %v", got, want)
	}
}

func TestValidate_NumbersBuiltInCode(t *testing.T) {
	t.Parallel()

	set := validSet()
	set.Spec.Guards = []opennfr.Predicate{{
		Threshold: "Inf",
		Bad:       &opennfr.Selector{Attributes: map[string]any{"b": json.Number("1.")}},
		Good:      &opennfr.Selector{Attributes: map[string]any{"g": math.Inf(1)}},
	}}

	report := &opennfr.EvaluationReport{Spec: opennfr.EvaluationReportSpec{
		Run:       &opennfr.Run{Attributes: map[string]any{"id": json.Number("x")}},
		Evaluator: opennfr.Evaluator{RelativeError: "NaN"},
		Requirements: []opennfr.RequirementResult{{Criteria: []opennfr.PredicateResult{{
			Threshold:   "1,5",
			ActualValue: "+Inf",
			Paths:       []opennfr.PathResult{{ActualValue: "-Inf"}},
		}}}},
	}}

	const criterion = "/spec/requirements/0/criteria/0"

	tests := map[string]struct {
		doc  opennfr.Document
		want []finding
	}{
		"set": {doc: set, want: []finding{
			{opennfr.CodeWrongType, "/spec/guards/0/bad/b"},
			{opennfr.CodeNonFiniteNumber, "/spec/guards/0/good/g"},
			{opennfr.CodeNonFiniteNumber, "/spec/guards/0/threshold"},
		}},
		"report": {doc: report, want: []finding{
			{opennfr.CodeNonFiniteNumber, "/spec/evaluator/relativeError"},
			{opennfr.CodeNonFiniteNumber, criterion + "/actualValue"},
			{opennfr.CodeNonFiniteNumber, criterion + "/paths/0/actualValue"},
			{opennfr.CodeWrongType, criterion + "/threshold"},
			{opennfr.CodeWrongType, "/spec/run/attributes/id"},
		}},
	}

	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			if got := findingsOf(t, tt.doc.Validate()); !reflect.DeepEqual(got, tt.want) {
				t.Errorf("problems = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestEvaluationReport_Validate(t *testing.T) {
	t.Parallel()

	var report opennfr.EvaluationReport
	if err := decodeFile(t, "../../conformance/evaluationreport/valid/pass.yaml", &report); err != nil {
		t.Fatal(err)
	}

	if err := report.Validate(); err != nil {
		t.Fatalf("Validate() = %v, want nil", err)
	}

	report.Spec.Outcome = opennfr.OutcomeFail

	want := []finding{{Code: opennfr.CodeOutcomeMismatch, Path: "/spec/outcome"}}
	if got := findingsOf(t, report.Validate()); !reflect.DeepEqual(got, want) {
		t.Errorf("problems = %v, want %v", got, want)
	}
}
