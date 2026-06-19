package main

import (
	"bufio"
	"encoding/json"
	"fmt"
	"io"
	"math"
	"sort"
	"strings"
)

const draftURL = "http://json-schema.org/draft-07/schema#"

const maxEnumValues = 6

// Schema is the subset of JSON Schema draft-07 emitted by the inferrer.
type Schema struct {
	Schema     string             `json:"$schema"`
	Title      string             `json:"title,omitempty"`
	Type       []string           `json:"type,omitempty"`
	Properties map[string]*Schema `json:"properties,omitempty"`
	Items      *Schema            `json:"items,omitempty"`
	Required   []string           `json:"required,omitempty"`
	Enum       []string           `json:"enum,omitempty"`
	Minimum    *float64           `json:"minimum,omitempty"`
	Maximum    *float64           `json:"maximum,omitempty"`
}

// typeOrder keeps the emitted type list stable between runs.
var typeOrder = []string{"object", "array", "string", "integer", "number", "boolean", "null"}

// node accumulates observations for one position in the document tree.
type node struct {
	types    map[string]bool
	props    map[string]*node
	counts   map[string]int
	objects  int
	item     *node
	values   map[string]bool
	enumOK   bool
	min, max *float64
}

func newNode() *node {
	return &node{
		types:  make(map[string]bool),
		props:  make(map[string]*node),
		counts: make(map[string]int),
		values: make(map[string]bool),
		enumOK: true,
	}
}

func (n *node) addType(name string) { n.types[name] = true }

func (n *node) trackNumber(f float64) {
	if f == math.Trunc(f) {
		n.addType("integer")
	} else {
		n.addType("number")
	}
	if n.min == nil || f < *n.min {
		v := f
		n.min = &v
	}
	if n.max == nil || f > *n.max {
		v := f
		n.max = &v
	}
}

func (n *node) trackString(s string) {
	n.addType("string")
	n.values[s] = true
	if len(n.values) > maxEnumValues {
		n.enumOK = false
	}
}

// merge folds one decoded JSON value into the node.
func (n *node) merge(v any) {
	switch t := v.(type) {
	case nil:
		n.addType("null")
	case bool:
		n.addType("boolean")
	case json.Number:
		f, err := t.Float64()
		if err != nil {
			n.addType("string")
			return
		}
		n.trackNumber(f)
	case float64:
		n.trackNumber(t)
	case string:
		n.trackString(t)
	case []any:
		n.addType("array")
		if n.item == nil {
			n.item = newNode()
		}
		for _, e := range t {
			n.item.merge(e)
		}
	case map[string]any:
		n.addType("object")
		n.objects++
		for k, val := range t {
			n.counts[k]++
			child := n.props[k]
			if child == nil {
				child = newNode()
				n.props[k] = child
			}
			child.merge(val)
		}
	default:
		n.addType("string")
	}
}

func (n *node) typeList() []string {
	out := make([]string, 0, len(n.types))
	for _, name := range typeOrder {
		if !n.types[name] {
			continue
		}
		if name == "integer" && n.types["number"] {
			continue
		}
		out = append(out, name)
	}
	return out
}

// toSchema converts the accumulated observations into a Schema value.
func (n *node) toSchema() *Schema {
	s := &Schema{Type: n.typeList()}
	if n.types["integer"] || n.types["number"] {
		s.Minimum = n.min
		s.Maximum = n.max
	}
	if n.item != nil {
		s.Items = n.item.toSchema()
	}
	if len(n.props) > 0 {
		s.Properties = make(map[string]*Schema, len(n.props))
		for k, child := range n.props {
			s.Properties[k] = child.toSchema()
		}
		for k, c := range n.counts {
			if c == n.objects {
				s.Required = append(s.Required, k)
			}
		}
		sort.Strings(s.Required)
	}
	if n.enumOK && len(n.values) > 0 && len(s.Type) == 1 && s.Type[0] == "string" {
		vals := make([]string, 0, len(n.values))
		for v := range n.values {
			vals = append(vals, v)
		}
		sort.Strings(vals)
		s.Enum = vals
	}
	return s
}

// inferReader reads JSONL records from r and returns the merged schema.
func inferReader(r io.Reader) (*Schema, int, error) {
	root := newNode()
	sc := bufio.NewScanner(r)
	sc.Buffer(make([]byte, 0, 64*1024), 4*1024*1024)
	line, records := 0, 0
	for sc.Scan() {
		line++
		raw := strings.TrimSpace(sc.Text())
		if raw == "" || strings.HasPrefix(raw, "#") {
			continue
		}
		dec := json.NewDecoder(strings.NewReader(raw))
		dec.UseNumber()
		var v any
		if err := dec.Decode(&v); err != nil {
			return nil, records, fmt.Errorf("line %d: %w", line, err)
		}
		root.merge(v)
		records++
	}
	if err := sc.Err(); err != nil {
		return nil, records, err
	}
	if records == 0 {
		return nil, 0, fmt.Errorf("no JSON records in input")
	}
	s := root.toSchema()
	s.Schema = draftURL
	return s, records, nil
}
