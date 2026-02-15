package main

import (
	"bytes"
	"encoding/json"
	"strings"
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

func TestStripAnsi(t *testing.T) {
	tests := []struct {
		name     string
		input    string
		expected string
	}{
		{"no ansi", "hello", "hello"},
		{"with color", "\x1b[32mhello\x1b[0m", "hello"},
		{"with bold", "\x1b[1mGET\x1b[0m", "GET"},
		{"mixed", "before\x1b[31;1mred\x1b[0mafter", "beforeredafter"},
		{"empty", "", ""},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			assert.Equal(t, tt.expected, stripAnsi(tt.input))
		})
	}
}

func TestVisibleLen(t *testing.T) {
	tests := []struct {
		name     string
		input    string
		expected int
	}{
		{"plain text", "hello", 5},
		{"with ansi", "\x1b[32mhello\x1b[0m", 5},
		{"empty", "", 0},
		{"only ansi", "\x1b[0m", 0},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			assert.Equal(t, tt.expected, visibleLen(tt.input))
		})
	}
}

func TestPadRight(t *testing.T) {
	tests := []struct {
		name     string
		input    string
		width    int
		expected string
	}{
		{"plain shorter", "hi", 5, "hi   "},
		{"plain exact", "hello", 5, "hello"},
		{"plain longer", "helloworld", 5, "helloworld"}, // not padded, visible len > width
		{"ansi shorter", "\x1b[32mhi\x1b[0m", 5, "\x1b[32mhi\x1b[0m   "},
		{"ansi exact", "\x1b[32mhello\x1b[0m", 5, "\x1b[32mhello\x1b[0m"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := padRight(tt.input, tt.width)
			assert.Equal(t, tt.expected, result)
			if visibleLen(tt.input) <= tt.width {
				assert.Equal(t, tt.width, visibleLen(result), "visible width should match for: %s", tt.name)
			}
		})
	}
}

func TestTablePrintWithAnsi(t *testing.T) {
	// Enable color to test ANSI handling
	old := color.NoColor
	color.NoColor = false
	t.Cleanup(func() { color.NoColor = old })

	var buf bytes.Buffer
	tbl := &table{
		writer:  &buf,
		headers: []string{"METHOD", "PATH"},
	}

	green := color.New(color.FgGreen, color.Bold)
	red := color.New(color.FgRed, color.Bold)

	tbl.addRow(green.Sprint("GET"), "/short")
	tbl.addRow(red.Sprint("DELETE"), "/very/long/path/here")
	tbl.print()

	lines := strings.Split(strings.TrimRight(buf.String(), "\n"), "\n")
	require.Len(t, lines, 3) // header + 2 rows

	// Find where PATH column starts in each line (visible position)
	// The second column should start at the same visible offset in all lines
	headerStripped := stripAnsi(lines[0])
	row1Stripped := stripAnsi(lines[1])
	row2Stripped := stripAnsi(lines[2])

	headerPathIdx := strings.Index(headerStripped, "PATH")
	row1PathIdx := strings.Index(row1Stripped, "/short")
	row2PathIdx := strings.Index(row2Stripped, "/very/long/path/here")

	assert.Equal(t, headerPathIdx, row1PathIdx, "PATH column should start at same position in header and row1")
	assert.Equal(t, headerPathIdx, row2PathIdx, "PATH column should start at same position in header and row2")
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
