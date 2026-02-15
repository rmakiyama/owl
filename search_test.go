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
	color.NoColor = true
	c := color.New(color.FgYellow, color.Bold)

	tests := []struct {
		name    string
		s       string
		keyword string
		want    string
	}{
		{"match", "List all pets", "pet", "List all pets"},
		{"case insensitive", "List all Pets", "pet", "List all Pets"},
		{"no match", "List all dogs", "pet", "List all dogs"},
		{"empty keyword", "List all pets", "", "List all pets"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := highlightKeyword(tt.s, tt.keyword, c)
			assert.Equal(t, tt.want, result)
		})
	}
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
