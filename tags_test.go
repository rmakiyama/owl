package main

import (
	"bytes"
	"encoding/json"
	"testing"

	"github.com/fatih/color"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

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
