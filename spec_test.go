package main

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestLoadSpecFromPath(t *testing.T) {
	t.Run("valid spec", func(t *testing.T) {
		doc, err := loadSpecFromPath("testdata/petstore.yaml")
		require.NoError(t, err)
		require.NotNil(t, doc)
		assert.NotNil(t, doc.Paths)

		// Verify expected paths exist
		petPath := doc.Paths.PathItems.GetOrZero("/pets")
		assert.NotNil(t, petPath)
		assert.NotNil(t, petPath.Get)
		assert.NotNil(t, petPath.Post)

		petIDPath := doc.Paths.PathItems.GetOrZero("/pets/{petId}")
		assert.NotNil(t, petIDPath)
		assert.NotNil(t, petIDPath.Get)
		assert.NotNil(t, petIDPath.Delete)

		storePath := doc.Paths.PathItems.GetOrZero("/store/inventory")
		assert.NotNil(t, storePath)
		assert.NotNil(t, storePath.Get)
	})

	t.Run("nonexistent file", func(t *testing.T) {
		doc, err := loadSpecFromPath("testdata/nonexistent.yaml")
		assert.Error(t, err)
		assert.Nil(t, doc)
	})
}
