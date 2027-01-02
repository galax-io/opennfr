package opennfr

import (
	"encoding/json"
	"math"
)

// valueCheck finds the numbers of a document built in code that JSON cannot
// write. encoding/json fails on them without saying where they are.
type valueCheck []Problem

func (c *valueCheck) number(path string, number json.Number) {
	switch {
	case number == "" || isJSONNumber(string(number)):
		return
	case number == "NaN" || number == "Inf" || number == "+Inf" || number == "-Inf":
		*c = append(*c, Problem{Code: CodeNonFiniteNumber, Path: path, Message: "JSON has no such number"})
	default:
		*c = append(*c, Problem{Code: CodeWrongType, Path: path, Message: "not a number: " + brief(string(number))})
	}
}

func (c *valueCheck) attributes(path string, attributes map[string]any) {
	for name, value := range attributes {
		switch value := value.(type) {
		case json.Number:
			c.number(child(path, name), value)
		case float64:
			if math.IsNaN(value) || math.IsInf(value, 0) {
				*c = append(*c, Problem{
					Code: CodeNonFiniteNumber, Path: child(path, name), Message: "JSON has no such number",
				})
			}
		}
	}
}

func (c *valueCheck) predicates(path string, list []Predicate) {
	for i, predicate := range list {
		at := item(path, i)
		c.number(at+"/threshold", predicate.Threshold)

		if predicate.Bad != nil {
			c.attributes(at+"/bad", predicate.Bad.Attributes)
		}

		if predicate.Good != nil {
			c.attributes(at+"/good", predicate.Good.Attributes)
		}
	}
}

func (c *valueCheck) results(path string, list []PredicateResult) {
	for i, result := range list {
		at := item(path, i)
		c.number(at+"/threshold", result.Threshold)
		c.number(at+"/actualValue", result.ActualValue)

		for j, measured := range result.Paths {
			c.number(item(at+"/paths", j)+"/actualValue", measured.ActualValue)
		}
	}
}

func (s *RequirementSet) valueProblems() []Problem {
	var check valueCheck

	check.predicates("/spec/guards", s.Spec.Guards)

	for i, requirement := range s.Spec.Requirements {
		path := item("/spec/requirements", i)
		check.attributes(path+"/selector", requirement.Selector.Attributes)
		check.predicates(path+"/guards", requirement.Guards)
		check.predicates(path+"/criteria", requirement.Criteria)
	}

	return check
}

func (r *EvaluationReport) valueProblems() []Problem {
	var check valueCheck

	if r.Spec.Run != nil {
		check.attributes("/spec/run/attributes", r.Spec.Run.Attributes)
	}

	check.number("/spec/evaluator/relativeError", r.Spec.Evaluator.RelativeError)

	for i, requirement := range r.Spec.Requirements {
		path := item("/spec/requirements", i)
		check.results(path+"/guards", requirement.Guards)
		check.results(path+"/criteria", requirement.Criteria)
	}

	return check
}
