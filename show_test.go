package main

import (
	"bytes"
	"encoding/json"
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

func TestPrintExample(t *testing.T) {
	color.NoColor = true
	doc, err := loadSpecFromPath("testdata/petstore.yaml")
	require.NoError(t, err)

	// Pet schema has an example
	petPath := doc.Paths.PathItems.GetOrZero("/pets/{petId}")
	require.NotNil(t, petPath)
	getOp := petPath.Get
	require.NotNil(t, getOp)

	// Get response schema which should reference Pet (which has example)
	require.NotNil(t, getOp.Responses)
	resp200 := getOp.Responses.Codes.GetOrZero("200")
	require.NotNil(t, resp200)
	require.NotNil(t, resp200.Content)

	mediaType := resp200.Content.GetOrZero("application/json")
	require.NotNil(t, mediaType)
	schema := mediaType.Schema.Schema()
	require.NotNil(t, schema)
	require.NotNil(t, schema.Example, "Pet schema should have an example defined")

	var buf bytes.Buffer
	printExample(&buf, schema, "")
	out := buf.String()

	assert.Contains(t, out, "Example:")
	assert.Contains(t, out, "doggie")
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
