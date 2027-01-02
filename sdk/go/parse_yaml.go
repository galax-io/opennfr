package opennfr

import (
	"bytes"
	"encoding/json"
	"errors"
	"io"
	"math"
	"regexp"
	"strconv"
	"strings"

	"go.yaml.in/yaml/v3"
)

var yamlErrorLine = regexp.MustCompile(`^yaml: line (\d+):`)

// yamlParser walks the nodes of a YAML document and refuses what does not map
// one to one onto JSON.
type yamlParser struct {
	findings

	values  int
	limit   int
	stopped bool
}

func parseYAML(data []byte, limit int) parsed {
	decoder := yaml.NewDecoder(bytes.NewReader(data))

	var document yaml.Node

	err := decoder.Decode(&document)

	switch {
	case errors.Is(err, io.EOF):
		return parsed{problems: []Problem{{Code: CodeEmptyDocument, Message: "the input holds no document"}}}
	case err != nil:
		return parsed{problems: []Problem{syntaxProblem(err)}}
	case len(document.Content) != 1:
		return parsed{problems: []Problem{{Code: CodeEmptyDocument, Message: "the input holds no document"}}}
	}

	var next yaml.Node
	if err := decoder.Decode(&next); !errors.Is(err, io.EOF) {
		if err != nil {
			return parsed{problems: []Problem{syntaxProblem(err)}}
		}

		return parsed{problems: []Problem{{
			Code: CodeMultipleDocuments, Line: next.Line, Column: next.Column, Message: "one input holds one document",
		}}}
	}

	node := document.Content[0]
	parser := &yamlParser{limit: limit}
	root := &place{position: positionOf(node)}
	value := parser.node(node, root, 0)

	if parser.values > limit {
		return parsed{problems: tooMany(limit)}
	}

	return parsed{value: value, root: root, problems: parser.problems}
}

func syntaxProblem(err error) Problem {
	problem := Problem{Code: CodeSyntax, Message: err.Error()}

	if match := yamlErrorLine.FindStringSubmatch(err.Error()); match != nil {
		problem.Line, _ = strconv.Atoi(match[1])
	}

	return problem
}

func positionOf(node *yaml.Node) position { return position{line: node.Line, column: node.Column} }

func (p *yamlParser) report(code Code, node *yaml.Node, message string) {
	p.add(code, positionOf(node), message)
}

func (p *yamlParser) done() bool { return p.stopped || p.values > p.limit }

func (p *yamlParser) node(node *yaml.Node, here *place, depth int) any {
	if p.values++; p.values > p.limit {
		return nil
	}

	if node.Anchor != "" {
		p.report(CodeAnchor, node, "anchors are not allowed")
	}

	switch node.Kind {
	case yaml.AliasNode:
		p.report(CodeAlias, node, "aliases are not allowed")

		return nil
	case yaml.MappingNode, yaml.SequenceNode:
		if depth >= maxDepth {
			p.tooDeep(positionOf(node))

			return nil
		}

		p.collectionTag(node)

		if node.Kind == yaml.MappingNode {
			return p.mapping(node, here, depth)
		}

		return p.sequence(node, here, depth)
	case yaml.ScalarNode, yaml.DocumentNode:
		value := p.scalar(node)
		p.number(value, positionOf(node))

		return value
	}

	return nil
}

// collectionTag refuses the tags of an object or a list that say it is what JSON
// has not.
func (p *yamlParser) collectionTag(node *yaml.Node) {
	switch node.ShortTag() {
	case "!!merge":
		p.report(CodeMergeKey, node, "merge keys are not allowed")
	case "!!timestamp":
		p.report(CodeTimestamp, node, "quote a date to make it a string")
	}
}

func (p *yamlParser) mapping(node *yaml.Node, here *place, depth int) map[string]any {
	object := map[string]any{}

	for i := 0; i+1 < len(node.Content) && !p.done(); i += 2 {
		key, value := node.Content[i], node.Content[i+1]
		if len(key.Value) > maxKey {
			p.longKey(positionOf(key))
			p.stopped = true

			break
		}

		p.enter(key.Value)

		isString := p.stringKey(key)
		if _, repeated := object[key.Value]; isString && repeated {
			p.report(CodeDuplicateKey, key, "the key is repeated")
		}

		read := p.node(value, here.member(key.Value, positionOf(key)), depth+1)
		if isString {
			object[key.Value] = read
		}

		p.leave()
	}

	return object
}

// stringKey reports what is wrong with a key, and whether it is a string.
func (p *yamlParser) stringKey(key *yaml.Node) bool {
	if key.Anchor != "" {
		p.report(CodeAnchor, key, "anchors are not allowed")
	}

	switch {
	case key.ShortTag() == "!!merge" || key.Kind == yaml.ScalarNode && key.Value == "<<":
		p.report(CodeMergeKey, key, "merge keys are not allowed")
	case key.Kind == yaml.AliasNode:
		p.report(CodeAlias, key, "aliases are not allowed")
	case key.ShortTag() == "!!timestamp":
		p.report(CodeTimestamp, key, "quote a date to make it a string")
	case key.Kind != yaml.ScalarNode || key.ShortTag() != "!!str":
		p.report(CodeNonStringKey, key, "a key is a string: quote it")
	default:
		return true
	}

	return false
}

func (p *yamlParser) sequence(node *yaml.Node, here *place, depth int) []any {
	list := make([]any, 0, len(node.Content))

	for i, element := range node.Content {
		if p.done() {
			break
		}

		name := strconv.Itoa(i)
		p.enter(name)
		list = append(list, p.node(element, here.member(name, positionOf(element)), depth+1))
		p.leave()
	}

	return list
}

func (p *yamlParser) scalar(node *yaml.Node) any {
	switch node.ShortTag() {
	case "!!null":
		return nil
	case "!!bool":
		return p.boolean(node)
	case "!!int", "!!float":
		return p.numeric(node)
	case "!!timestamp":
		p.report(CodeTimestamp, node, "quote a date to make it a string")

		return nil
	case "!!merge":
		p.report(CodeMergeKey, node, "merge keys are not allowed")

		return nil
	default:
		return node.Value
	}
}

func (p *yamlParser) boolean(node *yaml.Node) any {
	switch node.Value {
	case "true", "True", "TRUE":
		return true
	case "false", "False", "FALSE":
		return false
	default:
		p.report(CodeSyntax, node, "not a boolean")

		return nil
	}
}

// numeric keeps a number as it is written where JSON writes it the same way,
// apart from digit separators and a plus sign, so that no digit is lost.
func (p *yamlParser) numeric(node *yaml.Node) any {
	plain := strings.ReplaceAll(node.Value, "_", "")
	if unsigned, found := strings.CutPrefix(plain, "+"); found && !strings.HasPrefix(unsigned, "-") {
		plain = unsigned
	}

	plain = withoutLeadingZeros(plain)

	switch {
	case strings.HasPrefix(plain, "."):
		plain = "0" + plain
	case strings.HasPrefix(plain, "-."):
		plain = "-0" + plain[1:]
	}

	if isJSONNumber(plain) {
		if node.ShortTag() == "!!int" && strings.ContainsAny(plain, ".eE") {
			p.report(CodeSyntax, node, "not an integer")

			return nil
		}

		return json.Number(plain)
	}

	var value any
	if err := node.Decode(&value); err != nil {
		p.report(CodeSyntax, node, err.Error())

		return nil
	}

	switch value := value.(type) {
	case int:
		return json.Number(strconv.Itoa(value))
	case int64:
		return json.Number(strconv.FormatInt(value, 10))
	case uint64:
		return json.Number(strconv.FormatUint(value, 10))
	case float64:
		if math.IsNaN(value) || math.IsInf(value, 0) {
			p.report(CodeNonFiniteNumber, node, "JSON has no such number")

			return nil
		}

		return json.Number(strconv.FormatFloat(value, 'g', -1, 64))
	default:
		return node.Value
	}
}

// withoutLeadingZeros drops the zeros before the digits of a decimal number. As
// YAML 1.2 and the gate of the repository read it, 010 is ten, while the YAML
// library reads eight.
func withoutLeadingZeros(number string) string {
	digits, negative := strings.CutPrefix(number, "-")

	trimmed := strings.TrimLeft(digits, "0")
	if trimmed == digits {
		return number
	}

	if trimmed == "" || trimmed[0] < '0' || trimmed[0] > '9' {
		trimmed = "0" + trimmed
	}

	if negative {
		return "-" + trimmed
	}

	return trimmed
}
