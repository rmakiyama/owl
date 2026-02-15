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

func TestGetOperationByMethod(t *testing.T) {
	doc, err := loadSpecFromPath("testdata/petstore.yaml")
	require.NoError(t, err)

	petPath := doc.Paths.PathItems.GetOrZero("/pets")
	require.NotNil(t, petPath)

	tests := []struct {
		method string
		isNil  bool
	}{
		{"GET", false},
		{"POST", false},
		{"DELETE", true},
		{"PUT", true},
		{"PATCH", true},
	}
	for _, tt := range tests {
		t.Run(tt.method, func(t *testing.T) {
			op := getOperationByMethod(petPath, tt.method)
			if tt.isNil {
				assert.Nil(t, op)
			} else {
				assert.NotNil(t, op)
			}
		})
	}
}

func TestRenderSchema(t *testing.T) {
	color.NoColor = true
	doc, err := loadSpecFromPath("testdata/petstore.yaml")
	require.NoError(t, err)

	// Get the Pet schema from POST /pets response
	petPath := doc.Paths.PathItems.GetOrZero("/pets")
	require.NotNil(t, petPath)
	postOp := petPath.Post
	require.NotNil(t, postOp)

	// Get schema from request body
	require.NotNil(t, postOp.RequestBody)
	require.NotNil(t, postOp.RequestBody.Content)

	for _, mediaType := range postOp.RequestBody.Content.FromOldest() {
		require.NotNil(t, mediaType.Schema)
		schema := mediaType.Schema.Schema()
		require.NotNil(t, schema)

		var buf bytes.Buffer
		renderSchema(&buf, schema, "", make(map[string]bool))
		out := buf.String()

		assert.Contains(t, out, "name")
		assert.Contains(t, out, "string")
		assert.Contains(t, out, "*") // required marker
	}
}

func TestRenderSchemaWithColor(t *testing.T) {
	old := color.NoColor
	color.NoColor = false
	t.Cleanup(func() { color.NoColor = old })

	doc, err := loadSpecFromPath("testdata/petstore.yaml")
	require.NoError(t, err)

	// Get NewPet schema (has required fields, descriptions)
	petPath := doc.Paths.PathItems.GetOrZero("/pets")
	require.NotNil(t, petPath)
	postOp := petPath.Post
	require.NotNil(t, postOp)
	require.NotNil(t, postOp.RequestBody)

	for _, mediaType := range postOp.RequestBody.Content.FromOldest() {
		require.NotNil(t, mediaType.Schema)
		schema := mediaType.Schema.Schema()
		require.NotNil(t, schema)

		var buf bytes.Buffer
		renderSchema(&buf, schema, "", make(map[string]bool))
		out := buf.String()

		// Property name should be bold (ANSI bold = \x1b[1m)
		assert.Contains(t, out, "\x1b[1mname\x1b[22m", "property name should be bold")

		// Type should be cyan (FgCyan = 36)
		assert.Contains(t, out, "\x1b[36m", "type should be cyan")

		// Required marker should be red bold
		assert.Contains(t, out, "\x1b[31;1m *\x1b[0;22m", "required marker should be red bold")

		// Description should be faint
		assert.Contains(t, out, "\x1b[2m", "description should be faint")
	}
}

func TestDecodeExample(t *testing.T) {
	doc, err := loadSpecFromPath("testdata/petstore.yaml")
	require.NoError(t, err)

	petPath := doc.Paths.PathItems.GetOrZero("/pets/{petId}")
	require.NotNil(t, petPath)

	resp200 := petPath.Get.Responses.Codes.GetOrZero("200")
	mediaType := resp200.Content.GetOrZero("application/json")
	schema := mediaType.Schema.Schema()

	val, ok := decodeExample(schema)
	assert.True(t, ok)
	m, _ := val.(map[string]any)
	assert.Equal(t, "doggie", m["name"])

	// nil schema
	_, ok = decodeExample(nil)
	assert.False(t, ok)
}

func TestShowStructured(t *testing.T) {
	doc, err := loadSpecFromPath("testdata/petstore.yaml")
	require.NoError(t, err)

	petPath := doc.Paths.PathItems.GetOrZero("/pets")
	require.NotNil(t, petPath)
	op := petPath.Get
	require.NotNil(t, op)

	t.Run("json", func(t *testing.T) {
		var buf bytes.Buffer
		err := showStructured(&buf, "json", "GET", "/pets", op)
		require.NoError(t, err)

		var parsed map[string]any
		err = json.Unmarshal(buf.Bytes(), &parsed)
		require.NoError(t, err)
		assert.Equal(t, "GET", parsed["method"])
		assert.Equal(t, "/pets", parsed["path"])
	})

	t.Run("yaml", func(t *testing.T) {
		var buf bytes.Buffer
		err := showStructured(&buf, "yaml", "GET", "/pets", op)
		require.NoError(t, err)
		assert.Contains(t, buf.String(), "method: GET")
		assert.Contains(t, buf.String(), "path: /pets")
	})
}

func TestStatusCodeColors(t *testing.T) {
	old := color.NoColor
	color.NoColor = false
	t.Cleanup(func() { color.NoColor = old })

	doc, err := loadSpecFromPath("testdata/petstore.yaml")
	require.NoError(t, err)

	// GET /pets has 200 and default responses
	var buf bytes.Buffer
	err = runShow(&buf, doc, "text", "GET", "/pets")
	require.NoError(t, err)
	out := buf.String()

	// 200 should be green (FgGreen = 32)
	assert.Contains(t, out, "\x1b[32;1m  200")

	// Test 3xx is yellow
	var buf3 bytes.Buffer
	err = runShow(&buf3, doc, "text", "GET", "/pets/old")
	require.NoError(t, err)
	out3 := buf3.String()
	// 301 should be yellow (FgYellow = 33)
	assert.Contains(t, out3, "\x1b[33;1m  301")
}

func TestRunShow(t *testing.T) {
	color.NoColor = true
	doc, err := loadSpecFromPath("testdata/petstore.yaml")
	require.NoError(t, err)

	t.Run("text format", func(t *testing.T) {
		var buf bytes.Buffer
		err := runShow(&buf, doc, "text", "GET", "/pets")
		require.NoError(t, err)

		out := buf.String()
		assert.Contains(t, out, "GET")
		assert.Contains(t, out, "/pets")
		assert.Contains(t, out, "List all pets")
		assert.Contains(t, out, "Parameters")
		assert.Contains(t, out, "limit")
		assert.Contains(t, out, "200")
	})

	t.Run("json format", func(t *testing.T) {
		var buf bytes.Buffer
		err := runShow(&buf, doc, "json", "GET", "/pets")
		require.NoError(t, err)

		var parsed map[string]any
		err = json.Unmarshal(buf.Bytes(), &parsed)
		require.NoError(t, err)
		assert.Equal(t, "GET", parsed["method"])
	})

	t.Run("path not found", func(t *testing.T) {
		var buf bytes.Buffer
		err := runShow(&buf, doc, "text", "GET", "/nonexistent")
		assert.Error(t, err)
		assert.Contains(t, err.Error(), "not found")
	})

	t.Run("method not found", func(t *testing.T) {
		var buf bytes.Buffer
		err := runShow(&buf, doc, "text", "PATCH", "/pets")
		assert.Error(t, err)
		assert.Contains(t, err.Error(), "not found")
	})

	t.Run("example section at end", func(t *testing.T) {
		var buf bytes.Buffer
		err := runShow(&buf, doc, "text", "GET", "/pets/{petId}")
		require.NoError(t, err)
		out := buf.String()

		assert.Contains(t, out, "Examples")
		assert.Contains(t, out, "200 Response:")
		assert.Contains(t, out, "doggie")

		// Examples section should appear after Responses
		responsesIdx := strings.Index(out, "Responses")
		examplesIdx := strings.Index(out, "Examples")
		assert.Greater(t, examplesIdx, responsesIdx)

		// Examples label should have zero indentation
		lines := strings.Split(out, "\n")
		for _, line := range lines {
			if strings.HasPrefix(line, "Examples") {
				assert.Equal(t, "Examples", strings.TrimRight(line, "\n\r"))
			}
		}
	})

	t.Run("no example section when no examples", func(t *testing.T) {
		var buf bytes.Buffer
		err := runShow(&buf, doc, "text", "GET", "/pets")
		require.NoError(t, err)
		assert.NotContains(t, buf.String(), "Examples")
	})

	t.Run("show with request body", func(t *testing.T) {
		var buf bytes.Buffer
		err := runShow(&buf, doc, "text", "POST", "/pets")
		require.NoError(t, err)

		out := buf.String()
		assert.Contains(t, out, "POST")
		assert.Contains(t, out, "Request Body")
		assert.Contains(t, out, "name")
	})
}
