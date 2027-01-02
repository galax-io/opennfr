package opennfr

import "slices"

// identity is what tells a predicate of a set from the others of its list.
func (p *Predicate) identity() string {
	if p.Name != "" {
		return p.Name
	}

	return string(p.Aggregation)
}

// duplicates reports every element whose identity an earlier one has.
func duplicates[T any](list []T, identity func(*T) string, path string, code Code, message string) []Problem {
	var problems []Problem

	seen := make(map[string]bool, len(list))

	for i := range list {
		id := identity(&list[i])
		if seen[id] {
			problems = append(problems, Problem{Code: code, Path: item(path, i), Message: message + " " + brief(id)})
		}

		seen[id] = true
	}

	return problems
}

func duplicatePredicates(list []Predicate, path string) []Problem {
	return duplicates(list, (*Predicate).identity, path, CodeDuplicatePredicate,
		"an earlier predicate of the list is also")
}

func (s *RequirementSet) ruleProblems() []Problem {
	problems := duplicatePredicates(s.Spec.Guards, "/spec/guards")
	runGuards := make(map[string]bool, len(s.Spec.Guards))

	for i := range s.Spec.Guards {
		runGuards[s.Spec.Guards[i].identity()] = true
	}

	for i, requirement := range s.Spec.Requirements {
		path := item("/spec/requirements", i)
		problems = append(problems, duplicatePredicates(requirement.Guards, path+"/guards")...)
		problems = append(problems, duplicatePredicates(requirement.Criteria, path+"/criteria")...)

		for j := range requirement.Guards {
			if id := requirement.Guards[j].identity(); runGuards[id] {
				problems = append(problems, Problem{
					Code: CodeGuardTaken, Path: item(path+"/guards", j), Message: "a run guard is already " + brief(id),
				})
			}
		}
	}

	return problems
}

// rollUp is the outcome of a whole made of the given outcomes.
func rollUp[T any](list []T, outcome func(*T) Outcome) Outcome {
	result := OutcomePass

	for i := range list {
		switch outcome(&list[i]) {
		case OutcomeFail:
			return OutcomeFail
		case OutcomeNotAssertable:
			result = OutcomeNotAssertable
		case OutcomePass:
		}
	}

	return result
}

func outcomeMismatch(path string, want Outcome) Problem {
	return Problem{
		Code: CodeOutcomeMismatch, Path: path + "/outcome", Message: "the parts roll up to " + string(want),
	}
}

func predicateOutcome(p *PredicateResult) Outcome { return p.Outcome }

func (r *EvaluationReport) ruleProblems() []Problem {
	requirements := r.Spec.Requirements
	problems := duplicates(requirements, func(result *RequirementResult) string { return result.Name },
		"/spec/requirements", CodeDuplicateRequirement, "an earlier requirement is also")

	for i := range requirements {
		problems = append(problems, requirements[i].problems(item("/spec/requirements", i))...)
	}

	want := rollUp(requirements, func(result *RequirementResult) Outcome { return result.Outcome })
	if len(requirements) > 0 && r.Spec.Outcome != want {
		problems = append(problems, outcomeMismatch("/spec", want))
	}

	return problems
}

func (r *RequirementResult) problems(path string) []Problem {
	var problems []Problem

	lists := []struct {
		path string
		list []PredicateResult
	}{{path + "/guards", r.Guards}, {path + "/criteria", r.Criteria}}

	for _, predicates := range lists {
		problems = append(problems, duplicates(predicates.list,
			func(result *PredicateResult) string { return result.PredicateID },
			predicates.path, CodeDuplicatePredicateID, "an earlier predicate of the list is also")...)

		for i, predicate := range predicates.list {
			want := rollUp(predicate.Paths, func(result *PathResult) Outcome { return result.Outcome })
			if len(predicate.Paths) > 0 && predicate.Outcome != want {
				problems = append(problems, outcomeMismatch(item(predicates.path, i), want))
			}
		}
	}

	return append(problems, r.outcomeProblems(path)...)
}

// outcomeProblems checks the outcome of a requirement against its guards: a
// violated guard leaves nothing assertable, and a guard that could not be
// checked leaves nothing to pass.
func (r *RequirementResult) outcomeProblems(path string) []Problem {
	has := func(outcome Outcome) bool {
		return slices.ContainsFunc(r.Guards, func(guard PredicateResult) bool { return guard.Outcome == outcome })
	}
	criteria := rollUp(r.Criteria, predicateOutcome)

	switch {
	case has(OutcomeFail):
		return r.consequences(path, func(outcome Outcome, reason Reason) bool {
			return outcome != OutcomeNotAssertable || reason != ReasonGuardViolated
		}, r.Outcome != OutcomeNotAssertable || r.Reason != ReasonGuardViolated)
	case has(OutcomeNotAssertable):
		want := OutcomeNotAssertable
		if criteria == OutcomeFail {
			want = OutcomeFail
		}

		return r.consequences(path,
			func(outcome Outcome, _ Reason) bool { return outcome == OutcomePass }, r.Outcome != want)
	case len(r.Criteria) > 0 && r.Outcome != criteria:
		return []Problem{outcomeMismatch(path, criteria)}
	default:
		return nil
	}
}

// consequences reports each criterion and path the guards forbid, and the
// requirement itself where its outcome is wrong.
func (r *RequirementResult) consequences(path string, forbidden func(Outcome, Reason) bool, wrong bool) []Problem {
	var problems []Problem

	report := func(at string) {
		problems = append(problems, Problem{
			Code: CodeGuardConsequence, Path: at, Message: "a guard forbids this outcome",
		})
	}

	for i, criterion := range r.Criteria {
		at := item(path+"/criteria", i)
		if forbidden(criterion.Outcome, criterion.Reason) {
			report(at)
		}

		for j, result := range criterion.Paths {
			if forbidden(result.Outcome, result.Reason) {
				report(item(at+"/paths", j))
			}
		}
	}

	if wrong {
		report(path)
	}

	return problems
}
