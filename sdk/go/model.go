package opennfr

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"maps"
)

// groupNameKey is the attribute a Selector keeps apart, as its value is a list.
const groupNameKey = "loadtest.group.name"

var (
	errGroupsTwice = errors.New("opennfr: a selector has Groups and the attribute " + groupNameKey)
	errNilSelector = errors.New("opennfr: nil selector")
)

// RequirementSet is the document a performance requirement is written in. Its
// apiVersion and kind are not fields: they are fixed by the type.
type RequirementSet struct {
	Metadata Metadata           `json:"metadata"`
	Spec     RequirementSetSpec `json:"spec"`
}

// Metadata names a document.
type Metadata struct {
	Name        string            `json:"name"`
	DisplayName string            `json:"displayName,omitempty"`
	Annotations map[string]string `json:"annotations,omitzero"`
}

// RequirementSetSpec is the content of a requirement set.
type RequirementSetSpec struct {
	// Guards are the run guards: conditions of the whole run that every
	// requirement assumes.
	Guards       []Predicate   `json:"guards,omitzero"`
	Requirements []Requirement `json:"requirements,omitzero"`
}

// Requirement is one statement about one set of requests.
type Requirement struct {
	Name        string      `json:"name"`
	DisplayName string      `json:"displayName,omitempty"`
	Selector    Selector    `json:"selector"`
	Guards      []Predicate `json:"guards,omitzero"`
	Criteria    []Predicate `json:"criteria,omitzero"`
}

// Selector selects requests by their attributes, or traversals of a group. The
// empty selector selects every request.
type Selector struct {
	// Groups is the attribute loadtest.group.name: the recorded group names,
	// outermost first.
	Groups []string
	// Attributes holds every other attribute. A value is a string, a
	// json.Number or a bool; a decoded number is a json.Number.
	Attributes map[string]any
}

// MarshalJSON writes s as one object of attributes.
func (s Selector) MarshalJSON() ([]byte, error) {
	object := make(map[string]any, len(s.Attributes)+1)
	maps.Copy(object, s.Attributes)

	if s.Groups != nil {
		if _, found := object[groupNameKey]; found {
			return nil, errGroupsTwice
		}

		object[groupNameKey] = s.Groups
	}

	return json.Marshal(object)
}

// UnmarshalJSON reads an object of attributes into s, and leaves s as it is for
// null. It checks no more than the types that s needs: the document of the
// selector is checked as a whole.
func (s *Selector) UnmarshalJSON(data []byte) error {
	if s == nil {
		return errNilSelector
	}

	if string(bytes.TrimSpace(data)) == "null" {
		return nil
	}

	var object map[string]any
	if err := unmarshalNumbers(data, &object); err != nil {
		return fmt.Errorf("opennfr: read a selector: %w", err)
	}

	var loaded Selector

	if value, found := object[groupNameKey]; found {
		groups, err := groupNames(value)
		if err != nil {
			return err
		}

		loaded.Groups = groups

		delete(object, groupNameKey)
	}

	if len(object) > 0 {
		loaded.Attributes = object
	}

	*s = loaded

	return nil
}

func groupNames(value any) ([]string, error) {
	list, ok := value.([]any)
	if !ok {
		return nil, fmt.Errorf("opennfr: read a selector: %s is not a list", groupNameKey)
	}

	names := make([]string, 0, len(list))

	for _, element := range list {
		name, ok := element.(string)
		if !ok {
			return nil, fmt.Errorf("opennfr: read a selector: %s holds other than strings", groupNameKey)
		}

		names = append(names, name)
	}

	return names, nil
}

// Predicate is one machine-checkable statement: a criterion or a guard. Its
// identity is Name, or Aggregation where Name is empty.
type Predicate struct {
	Name        string      `json:"name,omitempty"`
	DisplayName string      `json:"displayName,omitempty"`
	Metric      string      `json:"metric,omitempty"`
	Bad         *Selector   `json:"bad,omitzero"`
	Good        *Selector   `json:"good,omitzero"`
	Aggregation Aggregation `json:"aggregation"`
	Op          Op          `json:"op"`
	// Threshold is kept as written, so that no digit is lost.
	Threshold json.Number `json:"threshold,omitzero"`
	Unit      Unit        `json:"unit"`
}

// Aggregation says how a measurement is reduced to one number: avg, min, max,
// count, rate, sum, stddev, or a percentile such as p95 or p99.9.
type Aggregation string

// Unit is the unit of a threshold, as the schema lists them.
type Unit string

// Op compares a measured value with a threshold.
type Op string

// The comparisons of the format.
const (
	OpLT  Op = "lt"
	OpLTE Op = "lte"
	OpGT  Op = "gt"
	OpGTE Op = "gte"
	OpEQ  Op = "eq"
	OpNEQ Op = "neq"
)

// EvaluationReport is the result of evaluating a run against a requirement set.
// Its apiVersion and kind are not fields: they are fixed by the type.
type EvaluationReport struct {
	Metadata Metadata             `json:"metadata"`
	Spec     EvaluationReportSpec `json:"spec"`
}

// EvaluationReportSpec is the content of an evaluation report.
type EvaluationReportSpec struct {
	RequirementSet RequirementSetRef   `json:"requirementSet"`
	Run            *Run                `json:"run,omitzero"`
	Evaluator      Evaluator           `json:"evaluator"`
	Outcome        Outcome             `json:"outcome"`
	Requirements   []RequirementResult `json:"requirements,omitzero"`
}

// RequirementSetRef names the requirement set a report evaluated.
type RequirementSetRef struct {
	Name string `json:"name"`
}

// Run identifies the evaluated run by OpenTelemetry attributes.
type Run struct {
	// Attributes values are strings, json.Numbers or bools.
	Attributes map[string]any `json:"attributes,omitzero"`
}

// Evaluator says what computed the values of a report.
type Evaluator struct {
	Name             string           `json:"name"`
	Version          string           `json:"version"`
	PercentileMethod PercentileMethod `json:"percentileMethod,omitempty"`
	RelativeError    json.Number      `json:"relativeError,omitzero"`
}

// PercentileMethod says how an evaluator computed percentiles.
type PercentileMethod string

// The percentile methods of the format.
const (
	PercentileExact        PercentileMethod = "exact"
	PercentileHDRHistogram PercentileMethod = "hdrhistogram"
	PercentileTDigest      PercentileMethod = "t-digest"
	PercentileFixedBuckets PercentileMethod = "fixed-buckets"
	PercentileUnknown      PercentileMethod = "unknown"
)

// RequirementResult is the result of one requirement.
type RequirementResult struct {
	Name        string            `json:"name"`
	DisplayName string            `json:"displayName,omitempty"`
	Outcome     Outcome           `json:"outcome"`
	Reason      Reason            `json:"reason,omitempty"`
	Guards      []PredicateResult `json:"guards,omitzero"`
	Criteria    []PredicateResult `json:"criteria,omitzero"`
}

// PredicateResult is the result of one criterion or guard. It carries either
// ActualValue or Paths.
type PredicateResult struct {
	PredicateID string       `json:"predicateId"`
	DisplayName string       `json:"displayName,omitempty"`
	Op          Op           `json:"op"`
	Threshold   json.Number  `json:"threshold,omitzero"`
	Unit        Unit         `json:"unit"`
	ActualValue json.Number  `json:"actualValue,omitzero"`
	Paths       []PathResult `json:"paths,omitzero"`
	Outcome     Outcome      `json:"outcome"`
	Reason      Reason       `json:"reason,omitempty"`
}

// PathResult is the result of one recorded request or group position.
type PathResult struct {
	Path        []string    `json:"path,omitzero"`
	ActualValue json.Number `json:"actualValue,omitzero"`
	Outcome     Outcome     `json:"outcome"`
	Reason      Reason      `json:"reason,omitempty"`
}

// Outcome is the verdict of a report, a requirement, a predicate or a path.
type Outcome string

// The outcomes of the format.
const (
	OutcomePass          Outcome = "pass"
	OutcomeFail          Outcome = "fail"
	OutcomeNotAssertable Outcome = "not-assertable"
)

// Reason explains an outcome that is not a pass.
type Reason string

// The reasons of the format.
const (
	ReasonThresholdNotMet      Reason = "threshold-not-met"
	ReasonGuardViolated        Reason = "guard-violated"
	ReasonPathNotFound         Reason = "path-not-found"
	ReasonNoData               Reason = "no-data"
	ReasonUnsupportedConstruct Reason = "unsupported-construct"
)
