package main

import (
	"testing"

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
