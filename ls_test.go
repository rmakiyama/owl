package main

import (
	"bytes"
	"encoding/json"
	"testing"

	"github.com/fatih/color"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestRunLs(t *testing.T) {
	color.NoColor = true
	doc, err := loadSpecFromPath("testdata/petstore.yaml")
	require.NoError(t, err)

	t.Run("text all endpoints", func(t *testing.T) {
		var buf bytes.Buffer
		err := runLs(&buf, doc, "text", "")
		require.NoError(t, err)

		out := buf.String()
		assert.Contains(t, out, "/pets")
		assert.Contains(t, out, "/store/inventory")
		assert.Contains(t, out, "GET")
		assert.Contains(t, out, "POST")
	})

	t.Run("text with tag filter", func(t *testing.T) {
		var buf bytes.Buffer
		err := runLs(&buf, doc, "text", "store")
		require.NoError(t, err)

		out := buf.String()
		assert.Contains(t, out, "/store/inventory")
		assert.NotContains(t, out, "/pets/{petId}")
	})

	t.Run("json format", func(t *testing.T) {
		var buf bytes.Buffer
		err := runLs(&buf, doc, "json", "")
		require.NoError(t, err)

		var parsed []map[string]any
		err = json.Unmarshal(buf.Bytes(), &parsed)
		require.NoError(t, err)
		assert.GreaterOrEqual(t, len(parsed), 3)
	})
}
