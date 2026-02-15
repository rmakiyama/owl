package main

import (
	"bytes"
	"encoding/json"
	"testing"

	"github.com/fatih/color"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestHighlightKeyword(t *testing.T) {
	c := color.New(color.FgYellow, color.Bold)

	t.Run("no match returns original", func(t *testing.T) {
		result := highlightKeyword("List all dogs", "pet", c)
		assert.Equal(t, "List all dogs", result)
	})

	t.Run("empty keyword returns original", func(t *testing.T) {
		result := highlightKeyword("List all pets", "", c)
		assert.Equal(t, "List all pets", result)
	})

	t.Run("match highlights keyword", func(t *testing.T) {
		// Enable color output to verify highlighting actually works
		old := color.NoColor
		color.NoColor = false
		t.Cleanup(func() { color.NoColor = old })

		result := highlightKeyword("List all pets", "pet", c)
		assert.NotEqual(t, "List all pets", result, "highlighted output should differ from plain text")
		assert.Contains(t, result, "List all ")
		assert.Contains(t, result, "s")
	})

	t.Run("case insensitive match", func(t *testing.T) {
		old := color.NoColor
		color.NoColor = false
		t.Cleanup(func() { color.NoColor = old })

		result := highlightKeyword("List all Pets", "pet", c)
		assert.NotEqual(t, "List all Pets", result, "highlighted output should differ from plain text")
	})
}

func TestAddMatches(t *testing.T) {
	doc, err := loadSpecFromPath("testdata/petstore.yaml")
	require.NoError(t, err)

	petPath := doc.Paths.PathItems.GetOrZero("/pets")
	require.NotNil(t, petPath)

	mops := getMethodOperations(petPath)
	require.NotEmpty(t, mops)

	t.Run("path match", func(t *testing.T) {
		var results []searchResult
		addMatches(&results, mops[0], "/pets", "pet")
		require.Len(t, results, 1)
		assert.Equal(t, "[Path]", results[0].matchType)
	})

	t.Run("summary match", func(t *testing.T) {
		var results []searchResult
		addMatches(&results, mops[0], "/animals", "list")
		require.Len(t, results, 1)
		assert.Equal(t, "[Summary]", results[0].matchType)
	})

	t.Run("no match", func(t *testing.T) {
		var results []searchResult
		addMatches(&results, mops[0], "/animals", "zzzzz")
		assert.Empty(t, results)
	})
}

func TestRunSearch(t *testing.T) {
	color.NoColor = true
	doc, err := loadSpecFromPath("testdata/petstore.yaml")
	require.NoError(t, err)

	t.Run("text default search", func(t *testing.T) {
		var buf bytes.Buffer
		err := runSearch(&buf, doc, "text", "pet", false, false)
		require.NoError(t, err)

		out := buf.String()
		assert.Contains(t, out, "/pets")
	})

	t.Run("text path only", func(t *testing.T) {
		var buf bytes.Buffer
		err := runSearch(&buf, doc, "text", "pet", true, false)
		require.NoError(t, err)

		out := buf.String()
		assert.Contains(t, out, "[Path]")
	})

	t.Run("text desc only", func(t *testing.T) {
		var buf bytes.Buffer
		err := runSearch(&buf, doc, "text", "list", false, true)
		require.NoError(t, err)

		out := buf.String()
		assert.Contains(t, out, "[Summary]")
	})

	t.Run("json format", func(t *testing.T) {
		var buf bytes.Buffer
		err := runSearch(&buf, doc, "json", "pet", false, false)
		require.NoError(t, err)

		var parsed []map[string]any
		err = json.Unmarshal(buf.Bytes(), &parsed)
		require.NoError(t, err)
		assert.NotEmpty(t, parsed)
	})
}
