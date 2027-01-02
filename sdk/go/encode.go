package opennfr

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"regexp"
	"slices"
	"strconv"
	"strings"

	"go.yaml.in/yaml/v3"
)

// oldBooleans are the strings YAML 1.1 reads as booleans, and sexagesimal what
// it reads as a number: a reader of that version must get the strings back.
var (
	oldBooleans = []string{
		"y", "Y", "yes", "Yes", "YES", "n", "N", "no", "No", "NO",
		"on", "On", "ON", "off", "Off", "OFF",
	}
	sexagesimal = regexp.MustCompile(`^[-+]?[0-9][0-9_]*(:[0-5]?[0-9])+(\.[0-9_]*)?$`)
)

// Encode writes doc as one YAML document that Decode reads. A document that is
// not valid, or too large for Decode, gives an *InvalidError and nothing is
// written.
func Encode(w io.Writer, doc Document) error {
	data, err := checked(doc, maxValues)
	if err != nil {
		return err
	}

	text, err := toYAML(data)
	if err != nil {
		return fmt.Errorf("opennfr: write the document: %w", err)
	}

	if len(text) > maxBytes {
		return invalid(tooLarge())
	}

	if problems := numberSigns(text); problems != nil {
		return invalid(problems...)
	}

	if _, err := w.Write(text); err != nil {
		return fmt.Errorf("opennfr: write the document: %w", err)
	}

	return nil
}

// MarshalJSON writes s as a JSON document, if s is valid.
func (s RequirementSet) MarshalJSON() ([]byte, error) {
	return checked(&s, noLimit)
}

// MarshalJSON writes r as a JSON document, if r is valid.
func (r EvaluationReport) MarshalJSON() ([]byte, error) {
	return checked(&r, noLimit)
}

// toYAML writes the JSON of a document as YAML, with its keys in the same order.
func toYAML(data []byte) ([]byte, error) {
	decoder := json.NewDecoder(bytes.NewReader(data))
	decoder.UseNumber()

	root, err := yamlNode(decoder)
	if err != nil {
		return nil, err
	}

	var text bytes.Buffer

	encoder := yaml.NewEncoder(&text)
	encoder.SetIndent(2)

	if err := encoder.Encode(root); err != nil {
		return nil, err
	}

	if err := encoder.Close(); err != nil {
		return nil, err
	}

	return text.Bytes(), nil
}

func yamlNode(decoder *json.Decoder) (*yaml.Node, error) {
	token, err := decoder.Token()
	if err != nil {
		return nil, err
	}

	switch token := token.(type) {
	case json.Delim:
		node := &yaml.Node{Kind: yaml.SequenceNode}
		if token == '{' {
			node.Kind = yaml.MappingNode
		}

		for decoder.More() {
			element, err := yamlNode(decoder)
			if err != nil {
				return nil, err
			}

			node.Content = append(node.Content, element)
		}

		_, err := decoder.Token()

		return node, err
	case string:
		return yamlString(token), nil
	case json.Number:
		return &yaml.Node{Kind: yaml.ScalarNode, Value: token.String()}, nil
	case bool:
		return &yaml.Node{Kind: yaml.ScalarNode, Value: strconv.FormatBool(token)}, nil
	default:
		return &yaml.Node{Kind: yaml.ScalarNode, Value: "null"}, nil
	}
}

func yamlString(value string) *yaml.Node {
	node := &yaml.Node{}
	node.SetString(value)

	quoted := strings.ContainsAny(value, "\n\r\t") || slices.Contains(oldBooleans, value) ||
		sexagesimal.MatchString(value) || isJSONNumber(value) ||
		value == "<<"
	if quoted {
		node.Style = yaml.DoubleQuotedStyle
	}

	return node
}
