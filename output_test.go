package main

import (
	"bytes"
	"encoding/json"
	"testing"

	"github.com/fatih/color"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestMethodColor(t *testing.T) {
	methods := []string{"GET", "POST", "PUT", "DELETE", "PATCH", "HEAD", "UNKNOWN"}
	for _, m := range methods {
		t.Run(m, func(t *testing.T) {
			c := methodColor(m)
			assert.NotNil(t, c)
		})
	}
}

func TestTablePrint(t *testing.T) {
	color.NoColor = true

	var buf bytes.Buffer
	tbl := &table{
		writer:  &buf,
		headers: []string{"NAME", "VALUE"},
	}
	tbl.addRow("foo", "bar")
	tbl.addRow("baz", "qux")
	tbl.print()

	out := buf.String()
	assert.Contains(t, out, "NAME")
	assert.Contains(t, out, "VALUE")
	assert.Contains(t, out, "foo")
	assert.Contains(t, out, "bar")
	assert.Contains(t, out, "baz")
	assert.Contains(t, out, "qux")
}

func TestPrintStructuredJSON(t *testing.T) {
	var buf bytes.Buffer
	data := []map[string]any{
		{"key": "a", "val": 1},
		{"key": "b", "val": 2},
	}
	err := printStructured(&buf, "json", data)
	require.NoError(t, err)

	var parsed []map[string]any
	err = json.Unmarshal(buf.Bytes(), &parsed)
	require.NoError(t, err)
	assert.Len(t, parsed, 2)
	assert.Equal(t, "a", parsed[0]["key"])
}

func TestPrintStructuredYAML(t *testing.T) {
	var buf bytes.Buffer
	data := []map[string]any{
		{"name": "test"},
	}
	err := printStructured(&buf, "yaml", data)
	require.NoError(t, err)
	assert.Contains(t, buf.String(), "name: test")
}
