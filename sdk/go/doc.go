// Package opennfr reads, validates and writes the two OpenNFR documents,
// RequirementSet and EvaluationReport.
//
// [Decode] reads a document from YAML or JSON and [Encode] writes it as YAML.
// Both document types also work with encoding/json. Every path runs the same
// checks: the published JSON Schema of the format, the rules that a
// schema cannot express, and, for YAML, the constructs that have no JSON form.
// A document that fails them yields an [*InvalidError] naming each problem.
//
// The package computes nothing: it neither measures a run nor decides its
// outcome.
package opennfr

// APIVersion is the apiVersion of the documents this package reads and writes.
const APIVersion = "opennfr.io/v1"
