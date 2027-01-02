package opennfr

import (
	"bytes"
	"encoding/json"
	"errors"
	"strconv"
	"unicode/utf8"
)

var errStopParsing = errors.New("stop parsing")

// jsonParser reads JSON token by token, to see repeated keys and places.
type jsonParser struct {
	findings

	decoder *json.Decoder
	data    []byte
	offset  int
	at      position
	values  int
	limit   int
}

func parseJSON(data []byte, limit int) parsed {
	data = bytes.TrimPrefix(data, byteOrderMark)

	if !json.Valid(data) {
		return parsed{problems: []Problem{{Code: CodeSyntax, Message: "the input is not JSON"}}}
	}

	if problems := validUTF8(data); problems != nil {
		return parsed{problems: problems}
	}

	parser := &jsonParser{
		decoder: json.NewDecoder(bytes.NewReader(data)),
		data:    data,
		at:      position{line: 1, column: 1},
		limit:   limit,
	}
	parser.decoder.UseNumber()

	root := &place{position: parser.nextStart()}

	value, err := parser.value(root, 0)
	if parser.values > limit {
		return parsed{problems: tooMany(limit)}
	}

	if err != nil && !errors.Is(err, errStopParsing) {
		parser.problems = append(parser.problems, Problem{Code: CodeSyntax, Message: err.Error()})
	}

	return parsed{value: value, root: root, problems: parser.problems}
}

// nextStart is the place where the next token begins.
func (p *jsonParser) nextStart() position {
	start := int(p.decoder.InputOffset())
	for start < len(p.data) && bytes.IndexByte([]byte(" \t\r\n,:"), p.data[start]) >= 0 {
		start++
	}

	for ; p.offset < start; p.offset++ {
		switch next := p.data[p.offset]; {
		case next == '\n':
			p.at.line++
			p.at.column = 1
		case utf8.RuneStart(next):
			p.at.column++
		}
	}

	return p.at
}

func (p *jsonParser) value(here *place, depth int) (any, error) {
	if p.values++; p.values > p.limit {
		return nil, errStopParsing
	}

	at := p.nextStart()

	token, err := p.decoder.Token()
	if err != nil {
		return nil, err
	}

	delimiter, ok := token.(json.Delim)
	if !ok {
		p.number(token, at)

		return token, nil
	}

	if depth >= maxDepth {
		p.tooDeep(at)

		return nil, errStopParsing
	}

	var value any
	if delimiter == '{' {
		value, err = p.object(here, depth)
	} else {
		value, err = p.list(here, depth)
	}

	if err != nil {
		return nil, err
	}

	_, err = p.decoder.Token()

	return value, err
}

func (p *jsonParser) object(here *place, depth int) (map[string]any, error) {
	object := map[string]any{}

	for p.decoder.More() {
		at := p.nextStart()

		token, err := p.decoder.Token()
		if err != nil {
			return nil, err
		}

		name, _ := token.(string)
		if len(name) > maxKey {
			p.longKey(at)

			return nil, errStopParsing
		}

		p.enter(name)

		_, repeated := object[name]

		switch {
		case name == "<<":
			p.add(CodeMergeKey, at, "merge keys are not allowed")
		case repeated:
			p.add(CodeDuplicateKey, at, "the key is repeated")
		}

		value, err := p.value(here.member(name, at), depth+1)
		if err != nil {
			return nil, err
		}

		p.leave()

		object[name] = value
	}

	return object, nil
}

func (p *jsonParser) list(here *place, depth int) ([]any, error) {
	list := []any{}

	for p.decoder.More() {
		name := strconv.Itoa(len(list))
		p.enter(name)

		value, err := p.value(here.member(name, p.nextStart()), depth+1)
		if err != nil {
			return nil, err
		}

		p.leave()

		list = append(list, value)
	}

	return list, nil
}
