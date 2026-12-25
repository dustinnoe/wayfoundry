// Package prompt implements the restricted Wayfoundry 0.1 prompt template language
// per WF-FILE-016..019 and WF-MODEL-003..004.
//
// Supported tags:
//   - {{ view.<field_path> }}
//   - {{#if view.<boolean_path>}} ... {{else}} ... {{/if}}
//   - {{#if view.<enum_path> == "<declared_enum_literal>"}} ... {{else}} ... {{/if}}
//   - {{#each view.<collection_path> as <item>}} ... {{ <item>.<field_path> }} ... {{/each}}
package prompt

import (
	"fmt"
	"math"
	"regexp"
	"strconv"
	"strings"
	"unicode/utf8"

	"github.com/dustinnoe/wayfoundry/wayfoundry/internal/canon"
)

const (
	MaxNestingDepth = 16
	MaxPromptBytes  = 512 * 1024 // 512 KiB
)

// Template is a parsed, statically validated Wayfoundry prompt template.
type Template struct {
	NormalizedSource string
	Digest           string
	Nodes            []Node
	ReferencedPaths  []FieldRef
}

// ParseError is a structured prompt template diagnostic with 1-based line and column.
type ParseError struct {
	RequirementID string
	Line          int
	Column        int
	Message       string
}

func (e *ParseError) Error() string {
	if e.Line > 0 {
		return fmt.Sprintf("%s: line %d, col %d: %s", e.RequirementID, e.Line, e.Column, e.Message)
	}
	return fmt.Sprintf("%s: %s", e.RequirementID, e.Message)
}

// FieldRef records a variable path referenced by a template for static type checking.
type FieldRef struct {
	Root         string   // "view" or loop variable
	Path         []string // JSON field names
	Kind         string   // "interp", "bool", "enum", "each"
	EnumLiteral  string
	ItemVar      string
	ParentScopes map[string][]string // loopVar -> collection path from view
	Line         int
	Column       int
}

// Node is a parsed template AST node.
type Node struct {
	Kind        string // "text", "var", "if_bool", "if_enum", "each"
	Text        string
	Root        string
	Path        []string
	EnumLiteral string
	ItemVar     string
	Then        []Node
	Else        []Node
	Body        []Node
}

var (
	tagOpenRe = regexp.MustCompile(`\{\{`)
	varExprRe = regexp.MustCompile(`^([a-z][a-z0-9_]*)\.([a-z][a-z0-9_]*(?:\.[a-z][a-z0-9_]*)*)$`)
	ifBoolRe  = regexp.MustCompile(`^#if\s+([a-z][a-z0-9_]*)\.([a-z][a-z0-9_]*(?:\.[a-z][a-z0-9_]*)*)$`)
	ifEnumRe  = regexp.MustCompile(`^#if\s+([a-z][a-z0-9_]*)\.([a-z][a-z0-9_]*(?:\.[a-z][a-z0-9_]*)*)\s*==\s*"([^"]+)"$`)
	eachRe    = regexp.MustCompile(`^#each\s+([a-z][a-z0-9_]*)\.([a-z][a-z0-9_]*(?:\.[a-z][a-z0-9_]*)*)\s+as\s+([a-z][a-z0-9_]*)$`)
)

// Parse parses and validates a prompt template without executing any application code (WF-MODEL-004).
func Parse(raw []byte) (*Template, error) {
	if !utf8.Valid(raw) {
		return nil, &ParseError{RequirementID: "WF-FILE-019", Line: 1, Column: 1, Message: "prompt template must be valid UTF-8"}
	}
	norm := string(canon.NormalizeLF(raw))
	if strings.TrimSpace(norm) == "" {
		return nil, &ParseError{RequirementID: "WF-FILE-017", Line: 1, Column: 1, Message: "prompt template must not be empty"}
	}
	tokens, err := tokenize(norm)
	if err != nil {
		return nil, err
	}
	p := &parser{
		tokens: tokens,
		scopes: map[string][]string{"view": nil},
	}
	nodes, err := p.parseBlock("", 0)
	if err != nil {
		return nil, err
	}
	if p.pos < len(p.tokens) {
		tok := p.tokens[p.pos]
		return nil, &ParseError{RequirementID: "WF-FILE-017", Line: tok.line, Column: tok.col, Message: fmt.Sprintf("unexpected closing tag %q", tok.content)}
	}
	return &Template{
		NormalizedSource: norm,
		Digest:           canon.DigestBytes([]byte(norm)),
		Nodes:            nodes,
		ReferencedPaths:  p.refs,
	}, nil
}

type token struct {
	isTag   bool
	content string
	line    int
	col     int
}

func advanceLineCol(s string, line, col int) (int, int) {
	for _, r := range s {
		if r == '\n' {
			line++
			col = 1
		} else {
			col++
		}
	}
	return line, col
}

func tokenize(src string) ([]token, error) {
	var out []token
	i := 0
	line, col := 1, 1
	for i < len(src) {
		openIdx := strings.Index(src[i:], "{{")
		if openIdx < 0 {
			out = append(out, token{isTag: false, content: src[i:], line: line, col: col})
			break
		}
		if openIdx > 0 {
			seg := src[i : i+openIdx]
			out = append(out, token{isTag: false, content: seg, line: line, col: col})
			line, col = advanceLineCol(seg, line, col)
		}
		tagLine, tagCol := line, col
		start := i + openIdx + 2
		closeIdx := strings.Index(src[start:], "}}")
		if closeIdx < 0 {
			return nil, &ParseError{RequirementID: "WF-FILE-017", Line: tagLine, Column: tagCol, Message: "unclosed template tag '{{'"}
		}
		inner := strings.TrimSpace(src[start : start+closeIdx])
		if inner == "" {
			return nil, &ParseError{RequirementID: "WF-FILE-017", Line: tagLine, Column: tagCol, Message: "empty template tag '{{}}'"}
		}
		out = append(out, token{isTag: true, content: inner, line: tagLine, col: tagCol})
		fullTag := src[i+openIdx : start+closeIdx+2]
		line, col = advanceLineCol(fullTag, line, col)
		i = start + closeIdx + 2
	}
	return out, nil
}

type parser struct {
	tokens []token
	pos    int
	scopes map[string][]string
	refs   []FieldRef
}

func (p *parser) snapshotScopes() map[string][]string {
	cp := make(map[string][]string, len(p.scopes))
	for k, v := range p.scopes {
		cp[k] = append([]string(nil), v...)
	}
	return cp
}

func (p *parser) parseBlock(stopTag string, depth int) ([]Node, error) {
	if depth > MaxNestingDepth {
		line, col := 1, 1
		if p.pos < len(p.tokens) {
			line, col = p.tokens[p.pos].line, p.tokens[p.pos].col
		}
		return nil, &ParseError{RequirementID: "WF-FILE-017", Line: line, Column: col, Message: fmt.Sprintf("template nesting exceeds maximum depth %d", MaxNestingDepth)}
	}
	var nodes []Node
	for p.pos < len(p.tokens) {
		tok := p.tokens[p.pos]
		if !tok.isTag {
			nodes = append(nodes, Node{Kind: "text", Text: tok.content})
			p.pos++
			continue
		}
		c := tok.content
		if c == stopTag || (stopTag == "/if" && c == "else") {
			return nodes, nil
		}
		if strings.HasPrefix(c, "/") || c == "else" {
			return nil, &ParseError{RequirementID: "WF-FILE-017", Line: tok.line, Column: tok.col, Message: fmt.Sprintf("unexpected tag {{%s}}", c)}
		}
		if m := ifEnumRe.FindStringSubmatch(c); m != nil {
			root, path, lit := m[1], strings.Split(m[2], "."), m[3]
			if _, ok := p.scopes[root]; !ok {
				return nil, &ParseError{RequirementID: "WF-FILE-018", Line: tok.line, Column: tok.col, Message: fmt.Sprintf("unknown template root %q", root)}
			}
			p.refs = append(p.refs, FieldRef{Root: root, Path: path, Kind: "enum", EnumLiteral: lit, ParentScopes: p.snapshotScopes(), Line: tok.line, Column: tok.col})
			p.pos++
			thenNodes, err := p.parseBlock("/if", depth+1)
			if err != nil {
				return nil, err
			}
			var elseNodes []Node
			if p.pos < len(p.tokens) && p.tokens[p.pos].isTag && p.tokens[p.pos].content == "else" {
				p.pos++
				elseNodes, err = p.parseBlock("/if", depth+1)
				if err != nil {
					return nil, err
				}
			}
			if p.pos >= len(p.tokens) || !p.tokens[p.pos].isTag || p.tokens[p.pos].content != "/if" {
				return nil, &ParseError{RequirementID: "WF-FILE-017", Line: tok.line, Column: tok.col, Message: "unclosed #if block"}
			}
			p.pos++
			nodes = append(nodes, Node{Kind: "if_enum", Root: root, Path: path, EnumLiteral: lit, Then: thenNodes, Else: elseNodes})
			continue
		}
		if m := ifBoolRe.FindStringSubmatch(c); m != nil {
			root, path := m[1], strings.Split(m[2], ".")
			if _, ok := p.scopes[root]; !ok {
				return nil, &ParseError{RequirementID: "WF-FILE-018", Line: tok.line, Column: tok.col, Message: fmt.Sprintf("unknown template root %q", root)}
			}
			p.refs = append(p.refs, FieldRef{Root: root, Path: path, Kind: "bool", ParentScopes: p.snapshotScopes(), Line: tok.line, Column: tok.col})
			p.pos++
			thenNodes, err := p.parseBlock("/if", depth+1)
			if err != nil {
				return nil, err
			}
			var elseNodes []Node
			if p.pos < len(p.tokens) && p.tokens[p.pos].isTag && p.tokens[p.pos].content == "else" {
				p.pos++
				elseNodes, err = p.parseBlock("/if", depth+1)
				if err != nil {
					return nil, err
				}
			}
			if p.pos >= len(p.tokens) || !p.tokens[p.pos].isTag || p.tokens[p.pos].content != "/if" {
				return nil, &ParseError{RequirementID: "WF-FILE-017", Line: tok.line, Column: tok.col, Message: "unclosed #if block"}
			}
			p.pos++
			nodes = append(nodes, Node{Kind: "if_bool", Root: root, Path: path, Then: thenNodes, Else: elseNodes})
			continue
		}
		if m := eachRe.FindStringSubmatch(c); m != nil {
			root, path, itemVar := m[1], strings.Split(m[2], "."), m[3]
			if _, ok := p.scopes[root]; !ok {
				return nil, &ParseError{RequirementID: "WF-FILE-018", Line: tok.line, Column: tok.col, Message: fmt.Sprintf("unknown template root %q", root)}
			}
			if itemVar == "view" {
				return nil, &ParseError{RequirementID: "WF-FILE-017", Line: tok.line, Column: tok.col, Message: "loop variable cannot shadow 'view'"}
			}
			if _, exists := p.scopes[itemVar]; exists {
				return nil, &ParseError{RequirementID: "WF-FILE-017", Line: tok.line, Column: tok.col, Message: fmt.Sprintf("duplicate loop variable %q", itemVar)}
			}
			p.refs = append(p.refs, FieldRef{Root: root, Path: path, Kind: "each", ItemVar: itemVar, ParentScopes: p.snapshotScopes(), Line: tok.line, Column: tok.col})
			p.pos++
			fullPath := append(append([]string(nil), p.scopes[root]...), path...)
			p.scopes[itemVar] = fullPath
			body, err := p.parseBlock("/each", depth+1)
			delete(p.scopes, itemVar)
			if err != nil {
				return nil, err
			}
			if p.pos >= len(p.tokens) || !p.tokens[p.pos].isTag || p.tokens[p.pos].content != "/each" {
				return nil, &ParseError{RequirementID: "WF-FILE-017", Line: tok.line, Column: tok.col, Message: "unclosed #each block"}
			}
			p.pos++
			nodes = append(nodes, Node{Kind: "each", Root: root, Path: path, ItemVar: itemVar, Body: body})
			continue
		}
		if m := varExprRe.FindStringSubmatch(c); m != nil {
			root, path := m[1], strings.Split(m[2], ".")
			if _, ok := p.scopes[root]; !ok {
				return nil, &ParseError{RequirementID: "WF-FILE-018", Line: tok.line, Column: tok.col, Message: fmt.Sprintf("unknown template root %q", root)}
			}
			p.refs = append(p.refs, FieldRef{Root: root, Path: path, Kind: "interp", ParentScopes: p.snapshotScopes(), Line: tok.line, Column: tok.col})
			p.pos++
			nodes = append(nodes, Node{Kind: "var", Root: root, Path: path})
			continue
		}
		return nil, &ParseError{RequirementID: "WF-FILE-017", Line: tok.line, Column: tok.col, Message: fmt.Sprintf("unsupported or disallowed template expression {{%s}}", c)}
	}
	return nodes, nil
}

// Render renders the parsed template against a decoded JSON view object (WF-FILE-019).
func (t *Template) Render(view map[string]any) (string, error) {
	var b strings.Builder
	env := map[string]any{"view": view}
	if err := renderNodes(&b, t.Nodes, env); err != nil {
		return "", err
	}
	if b.Len() > MaxPromptBytes {
		return "", fmt.Errorf("rendered prompt exceeds %d byte ceiling", MaxPromptBytes)
	}
	return b.String(), nil
}

func renderNodes(b *strings.Builder, nodes []Node, env map[string]any) error {
	for _, n := range nodes {
		switch n.Kind {
		case "text":
			b.WriteString(n.Text)
		case "var":
			val, ok := lookupPath(env[n.Root], n.Path)
			if !ok || val == nil {
				continue
			}
			b.WriteString(formatScalar(val))
		case "if_bool":
			val, ok := lookupPath(env[n.Root], n.Path)
			truthy := false
			if ok {
				if bv, isBool := val.(bool); isBool {
					truthy = bv
				}
			}
			if truthy {
				if err := renderNodes(b, n.Then, env); err != nil {
					return err
				}
			} else if len(n.Else) > 0 {
				if err := renderNodes(b, n.Else, env); err != nil {
					return err
				}
			}
		case "if_enum":
			val, ok := lookupPath(env[n.Root], n.Path)
			matched := false
			if ok {
				if sv, isStr := val.(string); isStr && sv == n.EnumLiteral {
					matched = true
				}
			}
			if matched {
				if err := renderNodes(b, n.Then, env); err != nil {
					return err
				}
			} else if len(n.Else) > 0 {
				if err := renderNodes(b, n.Else, env); err != nil {
					return err
				}
			}
		case "each":
			val, ok := lookupPath(env[n.Root], n.Path)
			if !ok || val == nil {
				continue
			}
			arr, isArr := val.([]any)
			if !isArr {
				return fmt.Errorf("prompt #each target is not an array")
			}
			for _, elem := range arr {
				env[n.ItemVar] = elem
				if err := renderNodes(b, n.Body, env); err != nil {
					delete(env, n.ItemVar)
					return err
				}
			}
			delete(env, n.ItemVar)
		}
		if b.Len() > MaxPromptBytes {
			return fmt.Errorf("rendered prompt exceeds %d byte ceiling", MaxPromptBytes)
		}
	}
	return nil
}

func lookupPath(cur any, path []string) (any, bool) {
	for _, seg := range path {
		m, ok := cur.(map[string]any)
		if !ok {
			return nil, false
		}
		v, exists := m[seg]
		if !exists {
			return nil, false
		}
		cur = v
	}
	return cur, true
}

func formatScalar(v any) string {
	switch tv := v.(type) {
	case string:
		return tv
	case bool:
		return strconv.FormatBool(tv)
	case int64:
		return strconv.FormatInt(tv, 10)
	case float64:
		if math.Trunc(tv) == tv {
			return strconv.FormatInt(int64(tv), 10)
		}
		return strconv.FormatFloat(tv, 'g', -1, 64)
	default:
		return fmt.Sprint(tv)
	}
}
