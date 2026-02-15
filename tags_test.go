package main

import (
	"bytes"
	"encoding/json"
	"testing"

	"github.com/fatih/color"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestContainsTag(t *testing.T) {
	tests := []struct {
		name   string
		tags   []string
		target string
		want   bool
	}{
		{"exact match", []string{"pets", "store"}, "pets", true},
		{"case insensitive", []string{"Pets", "Store"}, "pets", true},
		{"no match", []string{"pets", "store"}, "users", false},
		{"empty tags", []string{}, "pets", false},
		{"empty target", []string{"pets"}, "", false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			assert.Equal(t, tt.want, containsTag(tt.tags, tt.target))
		})
	}
}

func TestGetOperations(t *testing.T) {
	doc, err := loadSpecFromPath("testdata/petstore.yaml")
	require.NoError(t, err)

	petPath := doc.Paths.PathItems.GetOrZero("/pets")
	require.NotNil(t, petPath)

	ops := getOperations(petPath)
	assert.Len(t, ops, 2)
}

func TestGetMethodOperations(t *testing.T) {
	doc, err := loadSpecFromPath("testdata/petstore.yaml")
	require.NoError(t, err)

	petIDPath := doc.Paths.PathItems.GetOrZero("/pets/{petId}")
	require.NotNil(t, petIDPath)

	mops := getMethodOperations(petIDPath)
	assert.Len(t, mops, 2)

	methods := make(map[string]bool)
	for _, mo := range mops {
		methods[mo.method] = true
	}
	assert.True(t, methods["GET"])
	assert.True(t, methods["DELETE"])
}

func TestRunTags(t *testing.T) {
	color.NoColor = true
	doc, err := loadSpecFromPath("testdata/petstore.yaml")
	require.NoError(t, err)

	t.Run("text format", func(t *testing.T) {
		var buf bytes.Buffer
		err := runTags(&buf, doc, "text")
		require.NoError(t, err)

		out := buf.String()
		assert.Contains(t, out, "pets")
		assert.Contains(t, out, "store")
		assert.Contains(t, out, "TAG")
		assert.Contains(t, out, "ENDPOINTS")
	})

	t.Run("json format", func(t *testing.T) {
		var buf bytes.Buffer
		err := runTags(&buf, doc, "json")
		require.NoError(t, err)

		var parsed []map[string]any
		err = json.Unmarshal(buf.Bytes(), &parsed)
		require.NoError(t, err)
		assert.GreaterOrEqual(t, len(parsed), 2)

		tags := make(map[string]bool)
		for _, item := range parsed {
			if tag, ok := item["tag"].(string); ok {
				tags[tag] = true
			}
		}
		assert.True(t, tags["pets"])
		assert.True(t, tags["store"])
	})
}
