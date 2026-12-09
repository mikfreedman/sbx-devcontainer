// Package jsonc parses JSON with comments and trailing commas, the dialect
// devcontainer.json is written in, into a tree that keeps the byte offset of
// every key and value so diagnostics can point at a line.
package jsonc

import (
	"bytes"
	"encoding/json"
	"fmt"
	"sort"
	"strconv"
	"strings"
	"unicode/utf16"
	"unicode/utf8"
)

// maxDepth bounds nesting, matching encoding/json, so hostile input cannot
// exhaust the stack.
const maxDepth = 10000

// bom is the UTF-8 byte order mark.
const bom = "\xef\xbb\xbf"

// Kind is the JSON type of a Node.
type Kind int

// The JSON types.
const (
	Null Kind = iota
	Bool
	Number
	String
	Array
	Object
)

func (k Kind) String() string {
	switch k {
	case Null:
		return "null"
	case Bool:
		return "boolean"
	case Number:
		return "number"
	case String:
		return "string"
	case Array:
		return "array"
	case Object:
		return "object"
	default:
		return "Kind(" + strconv.Itoa(int(k)) + ")"
	}
}

// Node is one JSON value. Start and End are byte offsets into the source,
// End exclusive. Only the field matching Kind is set.
type Node struct {
	Kind       Kind
	Start, End int
	Bool       bool
	Number     json.Number
	String     string
	Elements   []*Node
	// Members are in source order. Duplicate keys are kept, so callers can
	// report them; the last one is the value JSON.parse would see.
	Members []Member
}

// Member is one key of an object.
type Member struct {
	Key              string
	KeyStart, KeyEnd int
	Value            *Node
}

// Interface returns the value as encoding/json would decode it with
// UseNumber: nil, bool, json.Number, string, []any or map[string]any.
func (n *Node) Interface() any {
	switch n.Kind {
	case Bool:
		return n.Bool
	case Number:
		return n.Number
	case String:
		return n.String
	case Array:
		out := make([]any, len(n.Elements))
		for i, e := range n.Elements {
			out[i] = e.Interface()
		}
		return out
	case Object:
		out := make(map[string]any, len(n.Members))
		for _, m := range n.Members {
			out[m.Key] = m.Value.Interface()
		}
		return out
	default:
		return nil
	}
}

// Position is a 1-based line and column. Columns count bytes.
type Position struct {
	Line, Column int
}

// Document is a parsed source.
type Document struct {
	Root       *Node
	lineStarts []int
}

// Position converts a byte offset into a line and column.
func (d *Document) Position(offset int) Position {
	return position(d.lineStarts, offset)
}

func position(lineStarts []int, offset int) Position {
	line := sort.Search(len(lineStarts), func(i int) bool { return lineStarts[i] > offset })
	return Position{Line: line, Column: offset - lineStarts[line-1] + 1}
}

func lineStarts(src []byte) []int {
	starts := []int{0}
	for i, b := range src {
		if b == '\n' {
			starts = append(starts, i+1)
		}
	}
	return starts
}

// SyntaxError reports malformed input.
type SyntaxError struct {
	Offset int
	Pos    Position
	Msg    string
}

func (e *SyntaxError) Error() string {
	return fmt.Sprintf("%d:%d: %s", e.Pos.Line, e.Pos.Column, e.Msg)
}

// Parse parses one JSONC value. A leading UTF-8 byte order mark is skipped.
func Parse(src []byte) (*Document, error) {
	p := &parser{src: src, lines: lineStarts(src)}
	if bytes.HasPrefix(src, []byte(bom)) {
		p.pos = len(bom)
	}
	root, err := p.document()
	if err != nil {
		return nil, err
	}
	return &Document{Root: root, lineStarts: p.lines}, nil
}

type parser struct {
	src   []byte
	lines []int
	pos   int
	depth int
}

func (p *parser) errorAt(offset int, format string, args ...any) error {
	return &SyntaxError{Offset: offset, Pos: position(p.lines, offset), Msg: fmt.Sprintf(format, args...)}
}

func (p *parser) document() (*Node, error) {
	n, err := p.value()
	if err != nil {
		return nil, err
	}
	if err := p.skipSpace(); err != nil {
		return nil, err
	}
	if p.pos < len(p.src) {
		return nil, p.errorAt(p.pos, "unexpected data after value")
	}
	return n, nil
}

// skipSpace skips whitespace and comments.
func (p *parser) skipSpace() error {
	for p.pos < len(p.src) {
		switch c := p.src[p.pos]; {
		case c == ' ' || c == '\t' || c == '\n' || c == '\r':
			p.pos++
		case p.hasPrefix("//"):
			end := bytes.IndexByte(p.src[p.pos:], '\n')
			if end < 0 {
				p.pos = len(p.src)
			} else {
				p.pos += end + 1
			}
		case p.hasPrefix("/*"):
			end := bytes.Index(p.src[p.pos+2:], []byte("*/"))
			if end < 0 {
				return p.errorAt(p.pos, "unterminated comment")
			}
			p.pos += 2 + end + 2
		default:
			return nil
		}
	}
	return nil
}

func (p *parser) hasPrefix(s string) bool {
	return bytes.HasPrefix(p.src[p.pos:], []byte(s))
}

func (p *parser) value() (*Node, error) {
	if err := p.skipSpace(); err != nil {
		return nil, err
	}
	if p.pos >= len(p.src) {
		return nil, p.errorAt(p.pos, "unexpected end of input")
	}
	start := p.pos
	switch c := p.src[p.pos]; {
	case c == '{':
		return p.object()
	case c == '[':
		return p.array()
	case c == '"':
		s, err := p.str()
		if err != nil {
			return nil, err
		}
		return &Node{Kind: String, Start: start, End: p.pos, String: s}, nil
	case c == '-' || (c >= '0' && c <= '9'):
		return p.number()
	case p.hasPrefix("true"):
		p.pos += len("true")
		return &Node{Kind: Bool, Start: start, End: p.pos, Bool: true}, nil
	case p.hasPrefix("false"):
		p.pos += len("false")
		return &Node{Kind: Bool, Start: start, End: p.pos}, nil
	case p.hasPrefix("null"):
		p.pos += len("null")
		return &Node{Kind: Null, Start: start, End: p.pos}, nil
	default:
		r, _ := utf8.DecodeRune(p.src[p.pos:])
		return nil, p.errorAt(p.pos, "unexpected character %q", r)
	}
}

func (p *parser) enter() error {
	p.depth++
	if p.depth > maxDepth {
		return p.errorAt(p.pos, "nesting too deep")
	}
	return nil
}

// list parses the elements of an array or object after its opening bracket,
// calling item for each and allowing a trailing comma before closer.
func (p *parser) list(closer byte, item func() error) error {
	if err := p.enter(); err != nil {
		return err
	}
	p.pos++
	if err := p.skipSpace(); err != nil {
		return err
	}
	if p.pos < len(p.src) && p.src[p.pos] == closer {
		p.pos++
		p.depth--
		return nil
	}
	for {
		if err := item(); err != nil {
			return err
		}
		if err := p.skipSpace(); err != nil {
			return err
		}
		if p.pos >= len(p.src) {
			return p.errorAt(p.pos, "unexpected end of input")
		}
		switch p.src[p.pos] {
		case closer:
			p.pos++
			p.depth--
			return nil
		case ',':
			p.pos++
			if err := p.skipSpace(); err != nil {
				return err
			}
			if p.pos < len(p.src) && p.src[p.pos] == closer {
				p.pos++
				p.depth--
				return nil
			}
		default:
			return p.errorAt(p.pos, "expected ',' or '%c'", closer)
		}
	}
}

func (p *parser) array() (*Node, error) {
	n := &Node{Kind: Array, Start: p.pos, Elements: []*Node{}}
	err := p.list(']', func() error {
		e, err := p.value()
		if err != nil {
			return err
		}
		n.Elements = append(n.Elements, e)
		return nil
	})
	if err != nil {
		return nil, err
	}
	n.End = p.pos
	return n, nil
}

func (p *parser) object() (*Node, error) {
	n := &Node{Kind: Object, Start: p.pos, Members: []Member{}}
	err := p.list('}', func() error {
		m, err := p.member()
		if err != nil {
			return err
		}
		n.Members = append(n.Members, m)
		return nil
	})
	if err != nil {
		return nil, err
	}
	n.End = p.pos
	return n, nil
}

// member parses one "key": value pair of an object.
func (p *parser) member() (Member, error) {
	if p.pos >= len(p.src) {
		return Member{}, p.errorAt(p.pos, "unexpected end of input")
	}
	if p.src[p.pos] != '"' {
		return Member{}, p.errorAt(p.pos, "expected string object key")
	}
	start := p.pos
	key, err := p.str()
	if err != nil {
		return Member{}, err
	}
	end := p.pos
	value, err := p.memberValue()
	if err != nil {
		return Member{}, err
	}
	return Member{Key: key, KeyStart: start, KeyEnd: end, Value: value}, nil
}

// memberValue parses the ": value" that follows an object key.
func (p *parser) memberValue() (*Node, error) {
	if err := p.skipSpace(); err != nil {
		return nil, err
	}
	if p.pos >= len(p.src) || p.src[p.pos] != ':' {
		return nil, p.errorAt(p.pos, "expected ':' after object key")
	}
	p.pos++
	return p.value()
}

// str parses a string literal starting at the opening quote. Invalid UTF-8
// and unpaired surrogates become U+FFFD, as in encoding/json.
func (p *parser) str() (string, error) {
	start := p.pos
	p.pos++
	var b strings.Builder
	for p.pos < len(p.src) {
		c := p.src[p.pos]
		switch {
		case c == '"':
			p.pos++
			return b.String(), nil
		case c == '\\':
			if err := p.escape(&b); err != nil {
				return "", err
			}
		case c < 0x20:
			return "", p.errorAt(p.pos, "control character in string")
		default:
			r, size := utf8.DecodeRune(p.src[p.pos:])
			b.WriteRune(r)
			p.pos += size
		}
	}
	return "", p.errorAt(start, "unterminated string")
}

// escape decodes one backslash escape at p.pos.
func (p *parser) escape(b *strings.Builder) error {
	start := p.pos
	if p.pos+1 >= len(p.src) {
		return p.errorAt(start, "unterminated string")
	}
	c := p.src[p.pos+1]
	if r, ok := simpleEscapes[c]; ok {
		b.WriteByte(r)
		p.pos += 2
		return nil
	}
	if c != 'u' {
		r, _ := utf8.DecodeRune(p.src[p.pos+1:])
		return p.errorAt(start, `invalid escape '\%c'`, r)
	}
	r, ok := p.hex4(p.pos + 2)
	if !ok {
		return p.errorAt(start, `invalid \u escape`)
	}
	p.pos += 6
	if utf16.IsSurrogate(r) {
		r2, ok := rune(0), false
		if p.hasPrefix(`\u`) {
			r2, ok = p.hex4(p.pos + 2)
		}
		if dec := utf16.DecodeRune(r, r2); ok && dec != utf8.RuneError {
			p.pos += 6
			r = dec
		} else {
			r = utf8.RuneError
		}
	}
	b.WriteRune(r)
	return nil
}

var simpleEscapes = map[byte]byte{
	'"': '"', '\\': '\\', '/': '/', 'b': '\b', 'f': '\f', 'n': '\n', 'r': '\r', 't': '\t',
}

func (p *parser) hex4(at int) (rune, bool) {
	if at+4 > len(p.src) {
		return 0, false
	}
	var r rune
	for _, c := range p.src[at : at+4] {
		var d byte
		switch {
		case c >= '0' && c <= '9':
			d = c - '0'
		case c >= 'a' && c <= 'f':
			d = c - 'a' + 10
		case c >= 'A' && c <= 'F':
			d = c - 'A' + 10
		default:
			return 0, false
		}
		r = r<<4 | rune(d)
	}
	return r, true
}

func (p *parser) number() (*Node, error) {
	start := p.pos
	p.consume('-')
	switch {
	case p.consume('0'):
	case p.digits():
	default:
		return nil, p.errorAt(p.pos, "invalid number")
	}
	if p.consume('.') && !p.digits() {
		return nil, p.errorAt(p.pos, "invalid number")
	}
	if p.consume('e') || p.consume('E') {
		if !p.consume('+') {
			p.consume('-')
		}
		if !p.digits() {
			return nil, p.errorAt(p.pos, "invalid number")
		}
	}
	return &Node{Kind: Number, Start: start, End: p.pos, Number: json.Number(p.src[start:p.pos])}, nil
}

func (p *parser) consume(c byte) bool {
	if p.pos < len(p.src) && p.src[p.pos] == c {
		p.pos++
		return true
	}
	return false
}

// digits consumes one or more decimal digits.
func (p *parser) digits() bool {
	start := p.pos
	for p.pos < len(p.src) && p.src[p.pos] >= '0' && p.src[p.pos] <= '9' {
		p.pos++
	}
	return p.pos > start
}
