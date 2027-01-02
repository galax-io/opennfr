package opennfr

import (
	"encoding/json"
	"errors"
	"math/big"
	"slices"
	"strings"
)

var errNilSet = errors.New("opennfr: nil requirement set")

// ValidateAgainst checks that r is a report of s: that it names the set, holds
// its requirements and lists each run guard in every one of them. It does not
// check either document on its own: Validate does.
func (r *EvaluationReport) ValidateAgainst(s *RequirementSet) error {
	if r == nil {
		return errNilDocument
	}

	if s == nil {
		return errNilSet
	}

	if r.Spec.RequirementSet.Name != s.Metadata.Name {
		return invalid(Problem{
			Code: CodeSetMismatch, Path: "/spec/requirementSet/name", Message: "the set is " + brief(s.Metadata.Name),
		})
	}

	var problems []Problem

	if required, reported := requirementNames(s), reportedNames(r); !slices.Equal(required, reported) {
		problems = append(problems, Problem{
			Code: CodeRequirementMismatch, Path: "/spec/requirements", Message: mismatch(required, reported),
		})
	}

	ids, guards := r.answers(s)

	for i := 0; i < len(ids) && len(problems) < maxProblems; i++ {
		problems = append(problems, r.runGuardProblems(guards, i, ids[i])...)
	}

	if len(problems) == 0 {
		return nil
	}

	return invalid(problems...)
}

func requirementNames(s *RequirementSet) []string {
	names := make([]string, 0, len(s.Spec.Requirements))
	for _, requirement := range s.Spec.Requirements {
		names = append(names, requirement.Name)
	}

	slices.Sort(names)

	return names
}

func reportedNames(r *EvaluationReport) []string {
	names := make([]string, 0, len(r.Spec.Requirements))
	for _, requirement := range r.Spec.Requirements {
		names = append(names, requirement.Name)
	}

	slices.Sort(names)

	return names
}

// maxNamed is how many requirements a mismatch names on each side.
const maxNamed = 10

// mismatch names the requirements only the set or only the report holds, from
// the sorted names of each.
func mismatch(required, reported []string) string {
	message := "the report and the set hold different requirements"

	if names := only(required, reported); names != "" {
		message += "; not in the report: " + names
	}

	if names := only(reported, required); names != "" {
		message += "; not in the set: " + names
	}

	return message
}

func only(names, others []string) string {
	var missing []string

	for _, name := range slices.Compact(slices.Clone(names)) {
		if _, found := slices.BinarySearch(others, name); !found && len(missing) < maxNamed {
			missing = append(missing, brief(name))
		}
	}

	return strings.Join(missing, ", ")
}

// answers lists the identifiers of the run guards of the set, each once, and for
// every requirement of the report says which of its guards answers which of
// them. An identifier of the report is looked up once, however long the lists.
func (r *EvaluationReport) answers(s *RequirementSet) ([]string, []map[int]int) {
	var ids []string

	numbers := make(map[string]int, len(s.Spec.Guards))

	for i := range s.Spec.Guards {
		if id := s.Spec.Guards[i].identity(); !hasKey(numbers, id) {
			numbers[id] = len(ids)
			ids = append(ids, id)
		}
	}

	answers := make([]map[int]int, len(r.Spec.Requirements))

	for i, requirement := range r.Spec.Requirements {
		answers[i] = map[int]int{}

		for j, guard := range slices.Backward(requirement.Guards) {
			if number, found := numbers[guard.PredicateID]; found {
				answers[i][number] = j
			}
		}
	}

	return ids, answers
}

func hasKey(numbers map[string]int, id string) bool {
	_, found := numbers[id]

	return found
}

// runGuardProblems checks that every requirement of the report lists the run
// guard, with the same result. It stops once it has maxProblems of them.
func (r *EvaluationReport) runGuardProblems(answers []map[int]int, number int, id string) []Problem {
	var (
		problems []Problem
		first    *PredicateResult
	)

	missing := "the run guard " + brief(id) + " is not listed"
	differs := "the run guard " + brief(id) + " has another result above"

	for i := 0; i < len(r.Spec.Requirements) && len(problems) < maxProblems; i++ {
		path := item("/spec/requirements", i) + "/guards"

		j, found := answers[i][number]
		if !found {
			problems = append(problems, Problem{Code: CodeRunGuardMissing, Path: path, Message: missing})

			continue
		}

		guard := &r.Spec.Requirements[i].Guards[j]

		if len(guard.Paths) > 0 {
			problems = append(problems, Problem{
				Code: CodeRunGuardPaths, Path: item(path, j) + "/paths", Message: "a run guard has no paths",
			})
		}

		switch {
		case first == nil:
			first = guard
		case !sameResult(first, guard):
			problems = append(problems, Problem{Code: CodeRunGuardDiffers, Path: item(path, j), Message: differs})
		}
	}

	return problems
}

// sameResult compares two results of one run guard, apart from their display
// names. Numbers are compared as values, so that 5 and 5.0 are the same.
func sameResult(a, b *PredicateResult) bool {
	return a.Op == b.Op && a.Unit == b.Unit && a.Outcome == b.Outcome && a.Reason == b.Reason &&
		sameNumber(a.Threshold, b.Threshold) && sameNumber(a.ActualValue, b.ActualValue) &&
		slices.EqualFunc(a.Paths, b.Paths, samePath)
}

func samePath(a, b PathResult) bool {
	return a.Outcome == b.Outcome && a.Reason == b.Reason && slices.Equal(a.Path, b.Path) &&
		sameNumber(a.ActualValue, b.ActualValue)
}

func sameNumber(a, b json.Number) bool {
	if a == b {
		return true
	}

	left, isLeft := exact(a)
	right, isRight := exact(b)

	return isLeft && isRight && left.Cmp(right) == 0
}

// exact is the value of a number the format takes, with every digit.
func exact(number json.Number) (*big.Rat, bool) {
	text := string(number)
	if !isJSONNumber(text) {
		return nil, false
	}

	if code, _ := numberProblem(text); code != "" {
		return nil, false
	}

	return new(big.Rat).SetString(text)
}
