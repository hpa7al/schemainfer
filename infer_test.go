package main

import (
	"strings"
	"testing"
)

const sampleJSONL = `{"id":1,"name":"ada","tags":["login"],"profile":{"shell":"bash"}}
{"id":2,"name":"lin","tags":[],"profile":{"shell":"zsh"},"active":true}
{"id":3,"name":"kim","tags":["admin","login"],"profile":{"shell":"bash"}}
`

func inferSample(t *testing.T) *Schema {
	t.Helper()
	s, records, err := inferReader(strings.NewReader(sampleJSONL))
	if err != nil {
		t.Fatalf("inferReader: %v", err)
	}
	if records != 3 {
		t.Fatalf("records = %d, want 3", records)
	}
	if s.Schema != draftURL {
		t.Fatalf("schema = %q, want %q", s.Schema, draftURL)
	}
	return s
}

func TestRootIsObject(t *testing.T) {
	s := inferSample(t)
	if len(s.Type) != 1 || s.Type[0] != "object" {
		t.Fatalf("root type = %v, want [object]", s.Type)
	}
}

func TestScalarTypes(t *testing.T) {
	s := inferSample(t)
	want := map[string]string{"id": "integer", "name": "string", "active": "boolean"}
	for key, typ := range want {
		prop, ok := s.Properties[key]
		if !ok {
			t.Fatalf("missing property %q", key)
		}
		if len(prop.Type) != 1 || prop.Type[0] != typ {
			t.Fatalf("%s type = %v, want [%s]", key, prop.Type, typ)
		}
	}
}

func TestRequiredTracksPresence(t *testing.T) {
	s := inferSample(t)
	got := strings.Join(s.Required, ",")
	if got != "id,name,profile,tags" {
		t.Fatalf("required = %q, want id,name,profile,tags", got)
	}
}

func TestArrayItems(t *testing.T) {
	s := inferSample(t)
	tags := s.Properties["tags"]
	if tags == nil || tags.Items == nil {
		t.Fatal("missing tags items")
	}
	if len(tags.Items.Type) != 1 || tags.Items.Type[0] != "string" {
		t.Fatalf("items type = %v, want [string]", tags.Items.Type)
	}
}

func TestEnumFromNestedStrings(t *testing.T) {
	s := inferSample(t)
	shell := s.Properties["profile"].Properties["shell"]
	if len(shell.Enum) != 2 || shell.Enum[0] != "bash" || shell.Enum[1] != "zsh" {
		t.Fatalf("enum = %v, want [bash zsh]", shell.Enum)
	}
}

func TestMalformedLineReportsNumber(t *testing.T) {
	_, _, err := inferReader(strings.NewReader("{\"ok\":1}\nnot json\n"))
	if err == nil {
		t.Fatal("expected an error")
	}
	if !strings.Contains(err.Error(), "line 2") {
		t.Fatalf("error = %v, want a line 2 report", err)
	}
}

func TestBlankAndCommentLines(t *testing.T) {
	src := "# header\n\n{\"a\":1}\n"
	s, records, err := inferReader(strings.NewReader(src))
	if err != nil {
		t.Fatalf("inferReader: %v", err)
	}
	if records != 1 {
		t.Fatalf("records = %d, want 1", records)
	}
	if s.Properties["a"] == nil {
		t.Fatal("missing property a")
	}
}

func TestEmptyInput(t *testing.T) {
	if _, _, err := inferReader(strings.NewReader("\n\n")); err == nil {
		t.Fatal("expected an error for empty input")
	}
}
