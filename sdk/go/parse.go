package opennfr

import (
	"bytes"
	"encoding/binary"
	"encoding/json"
	"math"
	"slices"
	"strconv"
	"strings"
	"unicode/utf16"
	"unicode/utf8"
)

// An input of Decode holds no more than maxValues values: objects, lists and
// scalars. Their memory grows far faster than the size of the input. Objects and
// lists are nested no deeper than maxDepth, and the format needs less than ten
// levels. A key takes no more than maxKey bytes. A number takes no more than
// maxNumber characters and its exponent is within maxExponent: exact arithmetic
// on a longer one costs far more than the text does. An InvalidError holds no
// more than maxProblems problems.
const (
	maxValues   = 200_000
	maxDepth    = 64
	maxKey      = 1024
	maxNumber   = 1000
	maxExponent = 1000
	maxProblems = 100
	// maxNumberSigns is how many # a YAML document may hold. The YAML library
	// goes through the comments that wait for their place at every level of
	// indentation it closes, so many of them under deep nesting take minutes.
	// A comment needs a #.
	maxNumberSigns = 10_000
	noLimit        = math.MaxInt
)

var byteOrderMark = []byte("\ufeff")

// parsed is an input as JSON values: map[string]any, []any, string,
// json.Number, bool and nil, with the place of each one.
type parsed struct {
	value    any
	root     *place
	problems []Problem
}

type position struct{ line, column int }

// place is where a value begins in the input, with the places of its members. A
// tree of them keeps one name for each value, where a JSON Pointer for each one
// would repeat the names of its parents.
type place struct {
	position

	members map[string]*place
}

// member returns the place of a member, which it records at the given position
// where the member is new.
func (p *place) member(name string, at position) *place {
	if found := p.members[name]; found != nil {
		return found
	}

	if p.members == nil {
		p.members = map[string]*place{}
	}

	added := &place{position: at}
	p.members[name] = added

	return added
}

// locate gives each problem that has none the place of its path, or of the
// nearest parent of the path.
func (p *place) locate(problems []Problem) {
	if p == nil {
		return
	}

	for i := range problems {
		if problems[i].Line > 0 {
			continue
		}

		at := p

		if rest, found := strings.CutPrefix(problems[i].Path, "/"); found {
			for name := range strings.SplitSeq(rest, "/") {
				next := at.members[pointerUnescaper.Replace(name)]
				if next == nil {
					break
				}

				at = next
			}
		}

		problems[i].Line, problems[i].Column = at.line, at.column
	}
}

// location is where a parser is: the names of the members it is inside.
type location []string

func (l location) pointer() string {
	var path strings.Builder

	for _, name := range l {
		path.WriteString("/" + pointerEscaper.Replace(name))
	}

	return path.String()
}

// findings keeps the first maxProblems problems a parser finds, with the path
// of the place it is at.
type findings struct {
	path     location
	problems []Problem
}

func (f *findings) add(code Code, at position, message string) {
	if len(f.problems) < maxProblems {
		f.problems = append(f.problems, Problem{
			Code: code, Path: f.path.pointer(), Line: at.line, Column: at.column, Message: message,
		})
	}
}

func (f *findings) enter(name string) { f.path = append(f.path, name) }

func (f *findings) leave() { f.path = f.path[:len(f.path)-1] }

func (f *findings) tooDeep(at position) {
	f.add(CodeTooLarge, at, "nested deeper than "+strconv.Itoa(maxDepth)+" levels")
}

func (f *findings) longKey(at position) {
	f.add(CodeTooLarge, at, "a key is longer than "+strconv.Itoa(maxKey)+" bytes")
}

func (f *findings) number(value any, at position) {
	if number, ok := value.(json.Number); ok {
		if code, message := numberProblem(string(number)); code != "" {
			f.add(code, at, message)
		}
	}
}

// numberProblem says why the format does not take a number that JSON can write:
// it does not fit a float64, or it is too long to be worked with. The code is
// empty where the number is taken.
func numberProblem(number string) (Code, string) {
	if len(number) > maxNumber {
		return CodeTooLarge, "a number is longer than " + strconv.Itoa(maxNumber) + " characters"
	}

	if _, err := strconv.ParseFloat(number, 64); err != nil {
		return CodeNonFiniteNumber, "the number does not fit a 64-bit float"
	}

	if e := strings.IndexAny(number, "eE"); e >= 0 {
		exponent, err := strconv.Atoi(number[e+1:])
		if err != nil || exponent > maxExponent || exponent < -maxExponent {
			return CodeTooLarge, "the exponent is beyond " + strconv.Itoa(maxExponent)
		}
	}

	return "", ""
}

var (
	pointerEscaper   = strings.NewReplacer("~", "~0", "/", "~1")
	pointerUnescaper = strings.NewReplacer("~1", "/", "~0", "~")
)

func child(path, name string) string { return path + "/" + pointerEscaper.Replace(name) }

func item(path string, index int) string { return path + "/" + strconv.Itoa(index) }

func tooMany(limit int) []Problem {
	return []Problem{{Code: CodeTooLarge, Message: "the input holds more than " + strconv.Itoa(limit) + " values"}}
}

// isJSONNumber reports whether text is a number as JSON writes one, with no
// space around it.
func isJSONNumber(text string) bool {
	digit := func(c byte) bool { return c >= '0' && c <= '9' }

	return text != "" && (text[0] == '-' || digit(text[0])) && digit(text[len(text)-1]) && json.Valid([]byte(text))
}

// parseInput reads data as JSON where it is JSON, and as YAML otherwise.
func parseInput(data []byte, limit int) parsed {
	data, ok := utf8Text(data)
	if !ok {
		return parsed{problems: []Problem{{Code: CodeSyntax, Message: "the input is not whole UTF-16"}}}
	}

	if json.Valid(bytes.TrimPrefix(data, byteOrderMark)) {
		return parseJSON(data, limit)
	}

	if line := tagDirective(data); line > 0 {
		return parsed{problems: []Problem{{Code: CodeSyntax, Line: line, Column: 1, Message: "%TAG is not allowed"}}}
	}

	if problems := numberSigns(data); problems != nil {
		return parsed{problems: problems}
	}

	return parseYAML(data, limit)
}

// numberSigns is the problem of YAML text with more # than maxNumberSigns.
func numberSigns(text []byte) []Problem {
	if bytes.Count(text, []byte("#")) <= maxNumberSigns {
		return nil
	}

	message := "a YAML document holds no more than " + strconv.Itoa(maxNumberSigns) + " #"

	return []Problem{{Code: CodeTooLarge, Message: message}}
}

// utf8Text turns UTF-16 text, which YAML tells by its byte order mark, into
// UTF-8. It reports false for UTF-16 that ends inside a unit.
func utf8Text(data []byte) ([]byte, bool) {
	var order binary.ByteOrder

	switch {
	case bytes.HasPrefix(data, []byte{0xff, 0xfe}):
		order = binary.LittleEndian
	case bytes.HasPrefix(data, []byte{0xfe, 0xff}):
		order = binary.BigEndian
	default:
		return data, true
	}

	if len(data)%2 != 0 {
		return nil, false
	}

	units := make([]uint16, len(data)/2-1)
	for i := range units {
		units[i] = order.Uint16(data[2*i+2:])
	}

	return []byte(string(utf16.Decode(units))), true
}

// lineBreaks are the ends of a line in YAML.
var lineBreaks = [][]byte{[]byte("\n"), []byte("\r"), []byte("\u0085"), []byte("\u2028"), []byte("\u2029")}

// tagDirective is the number of a line that begins with %TAG, or zero. The YAML
// library copies the prefix of such a directive into every value that uses it,
// and compares each directive with the ones before, so a short input takes any
// amount of memory and time. No document of the format needs one.
func tagDirective(data []byte) int {
	const directive = "%TAG"

	for at := 0; ; at += len(directive) {
		next := bytes.Index(data[at:], []byte(directive))
		if next < 0 {
			return 0
		}

		at += next
		before := data[:at]
		starts := len(before) == 0 || bytes.Equal(before, byteOrderMark) ||
			slices.ContainsFunc(lineBreaks, func(end []byte) bool {
				return bytes.HasSuffix(bytes.TrimSuffix(before, byteOrderMark), end)
			})

		if starts {
			return bytes.Count(before, []byte("\n")) + 1
		}
	}
}

func unmarshalNumbers(data []byte, target any) error {
	decoder := json.NewDecoder(bytes.NewReader(data))
	decoder.UseNumber()

	return decoder.Decode(target)
}

func validUTF8(data []byte) []Problem {
	if utf8.Valid(data) {
		return nil
	}

	return []Problem{{Code: CodeSyntax, Message: "the input is not UTF-8"}}
}
