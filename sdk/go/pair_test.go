package opennfr_test

import (
	"errors"
	"path/filepath"
	"reflect"
	"runtime"
	"strconv"
	"strings"
	"testing"

	opennfr "github.com/galax-io/opennfr/sdk/go"
)

func TestEvaluationReport_ValidateAgainst_Conformance(t *testing.T) {
	t.Parallel()

	for _, verdict := range []string{"valid", "invalid"} {
		dirs := glob(t, conformanceDir, "pair", verdict, "*")
		if len(dirs) == 0 {
			t.Fatalf("conformance/pair/%s holds no case", verdict)
		}

		for _, dir := range dirs {
			t.Run(verdict+"/"+filepath.Base(dir), func(t *testing.T) {
				t.Parallel()

				var set opennfr.RequirementSet
				if err := decodeFile(t, filepath.Join(dir, "set.yaml"), &set); err != nil {
					t.Fatalf("set: %v", err)
				}

				var report opennfr.EvaluationReport
				if err := decodeFile(t, filepath.Join(dir, "report.yaml"), &report); err != nil {
					t.Fatalf("report: %v", err)
				}

				err := report.ValidateAgainst(&set)
				if verdict == "invalid" {
					requireFindings(t, err, filepath.Join(dir, "errors.json"))

					return
				}

				if err != nil {
					t.Errorf("ValidateAgainst() = %v, want nil", err)
				}
			})
		}
	}
}

func TestEvaluationReport_ValidateAgainst_NilSet(t *testing.T) {
	t.Parallel()

	var report opennfr.EvaluationReport
	if err := report.ValidateAgainst(nil); err == nil {
		t.Error("ValidateAgainst(nil) = nil, want an error")
	}
}

func TestEvaluationReport_ValidateAgainst_RunGuardResults(t *testing.T) {
	t.Parallel()

	differs := []finding{{Code: opennfr.CodeRunGuardDiffers, Path: "/spec/requirements/1/guards/0"}}

	tests := map[string]struct {
		change func(guard *opennfr.PredicateResult)
		want   []finding
	}{
		"display name":              {change: func(g *opennfr.PredicateResult) { g.DisplayName = "other" }},
		"same value written apart":  {change: func(g *opennfr.PredicateResult) { g.ActualValue = "250.0" }},
		"same threshold written so": {change: func(g *opennfr.PredicateResult) { g.Threshold = "2e2" }},
		"actual value":              {change: func(g *opennfr.PredicateResult) { g.ActualValue = "251" }, want: differs},
		"no actual value":           {change: func(g *opennfr.PredicateResult) { g.ActualValue = "" }, want: differs},
		"threshold":                 {change: func(g *opennfr.PredicateResult) { g.Threshold = "201" }, want: differs},
		"op":                        {change: func(g *opennfr.PredicateResult) { g.Op = opennfr.OpGT }, want: differs},
		"unit":                      {change: func(g *opennfr.PredicateResult) { g.Unit = "ms" }, want: differs},
		"outcome":                   {change: func(g *opennfr.PredicateResult) { g.Outcome = opennfr.OutcomeFail }, want: differs},
		"reason": {
			change: func(g *opennfr.PredicateResult) { g.Reason = opennfr.ReasonNoData },
			want:   differs,
		},
	}

	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			set, report := runGuardPair(t)
			tt.change(&report.Spec.Requirements[1].Guards[0])

			err := report.ValidateAgainst(set)
			if tt.want == nil {
				if err != nil {
					t.Errorf("ValidateAgainst() = %v, want nil", err)
				}

				return
			}

			if got := findingsOf(t, err); !reflect.DeepEqual(got, tt.want) {
				t.Errorf("problems = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestEvaluationReport_ValidateAgainst_RunGuardPaths(t *testing.T) {
	t.Parallel()

	path := opennfr.PathResult{Path: []string{"GET /"}, ActualValue: "1", Outcome: opennfr.OutcomePass}

	tests := map[string]func(other *opennfr.PathResult){
		"path":    func(p *opennfr.PathResult) { p.Path = []string{"POST /"} },
		"value":   func(p *opennfr.PathResult) { p.ActualValue = "2" },
		"outcome": func(p *opennfr.PathResult) { p.Outcome = opennfr.OutcomeFail },
		"reason":  func(p *opennfr.PathResult) { p.Reason = opennfr.ReasonNoData },
	}

	for name, change := range tests {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			set, report := runGuardPair(t)

			other := path
			change(&other)

			report.Spec.Requirements[0].Guards[0].Paths = []opennfr.PathResult{path}
			report.Spec.Requirements[1].Guards[0].Paths = []opennfr.PathResult{other}

			want := []finding{
				{Code: opennfr.CodeRunGuardPaths, Path: "/spec/requirements/0/guards/0/paths"},
				{Code: opennfr.CodeRunGuardDiffers, Path: "/spec/requirements/1/guards/0"},
				{Code: opennfr.CodeRunGuardPaths, Path: "/spec/requirements/1/guards/0/paths"},
			}
			if got := findingsOf(t, report.ValidateAgainst(set)); !reflect.DeepEqual(got, want) {
				t.Errorf("problems = %v, want %v", got, want)
			}
		})
	}
}

func TestEvaluationReport_ValidateAgainst_NamesTheRequirements(t *testing.T) {
	t.Parallel()

	set, report := runGuardPair(t)
	report.Spec.Requirements[0].Name = "another"

	err := report.ValidateAgainst(set)

	invalid, ok := errors.AsType[*opennfr.InvalidError](err)
	if !ok {
		t.Fatalf("ValidateAgainst() = %v, want *opennfr.InvalidError", err)
	}

	message := invalid.Problems[0].Message
	for _, name := range []string{"another", set.Spec.Requirements[0].Name} {
		if !strings.Contains(message, name) {
			t.Errorf("message %q does not name %q", message, name)
		}
	}
}

func TestEvaluationReport_ValidateAgainst_NumbersApartInTheirLastDigit(t *testing.T) {
	t.Parallel()

	set, report := runGuardPair(t)
	if len(report.Spec.Requirements) < 2 {
		t.Fatal("the case needs two requirements")
	}

	report.Spec.Requirements[0].Guards[0].ActualValue = "9007199254740992"
	report.Spec.Requirements[1].Guards[0].ActualValue = "9007199254740993"

	findings := findingsOf(t, report.ValidateAgainst(set))
	if len(findings) != 1 || findings[0].Code != opennfr.CodeRunGuardDiffers {
		t.Errorf("problems = %v, want one %s", findings, opennfr.CodeRunGuardDiffers)
	}
}

func TestEvaluationReport_ValidateAgainst_ManyRunGuards(t *testing.T) {
	t.Parallel()

	set, report := runGuardPair(t)
	guard := set.Spec.Guards[0]
	set.Spec.Guards = nil

	for i := range 20_000 {
		guard.Name = "g" + strconv.Itoa(i)
		set.Spec.Guards = append(set.Spec.Guards, guard)
	}

	if got := len(findingsOf(t, report.ValidateAgainst(set))); got != 100 {
		t.Errorf("ValidateAgainst() gave %d problems, want 100", got)
	}
}

func TestEvaluationReport_ValidateAgainst_RunGuardListedTwice(t *testing.T) {
	t.Parallel()

	set, report := runGuardPair(t)
	want := len(set.Spec.Guards) * len(report.Spec.Requirements)
	set.Spec.Guards = append(set.Spec.Guards, set.Spec.Guards...)

	for i := range report.Spec.Requirements {
		report.Spec.Requirements[i].Guards = nil
	}

	if got := findingsOf(t, report.ValidateAgainst(set)); len(got) != want {
		t.Errorf("problems = %v, want %d", got, want)
	}
}

//nolint:paralleltest // it measures what the process allocates
func TestEvaluationReport_ValidateAgainst_LongIdentifiers(t *testing.T) {
	set, report := runGuardPair(t)
	long := opennfr.Aggregation("p99." + strings.Repeat("9", 500_000))
	set.Spec.Guards[0].Name, set.Spec.Guards[0].Aggregation = "", long

	result := report.Spec.Requirements[0]
	result.Guards = nil

	for i := range 5_000 {
		result.Name = "r" + strconv.Itoa(i)
		report.Spec.Requirements = append(report.Spec.Requirements, result)
	}

	var before, after runtime.MemStats

	runtime.ReadMemStats(&before)

	err := report.ValidateAgainst(set)

	runtime.ReadMemStats(&after)

	invalid, ok := errors.AsType[*opennfr.InvalidError](err)
	if !ok {
		t.Fatalf("ValidateAgainst() = %v, want *opennfr.InvalidError", err)
	}

	for _, problem := range invalid.Problems {
		if len(problem.Message) > 2_000 {
			t.Fatalf("a message of %d bytes: %.100s", len(problem.Message), problem.Message)
		}
	}

	if allocated := after.TotalAlloc - before.TotalAlloc; allocated > 50<<20 {
		t.Errorf("ValidateAgainst() allocated %d MiB", allocated>>20)
	}
}

func runGuardPair(t *testing.T) (*opennfr.RequirementSet, *opennfr.EvaluationReport) {
	t.Helper()

	dir := filepath.Join(conformanceDir, "pair", "valid", "run-guard")

	var set opennfr.RequirementSet
	if err := decodeFile(t, filepath.Join(dir, "set.yaml"), &set); err != nil {
		t.Fatal(err)
	}

	var report opennfr.EvaluationReport
	if err := decodeFile(t, filepath.Join(dir, "report.yaml"), &report); err != nil {
		t.Fatal(err)
	}

	return &set, &report
}
