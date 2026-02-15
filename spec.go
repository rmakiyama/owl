package main

import (
	"fmt"
	"os"
	"path/filepath"

	"github.com/pb33f/libopenapi"
	"github.com/pb33f/libopenapi/datamodel"
	v3high "github.com/pb33f/libopenapi/datamodel/high/v3"
	"github.com/urfave/cli/v3"
)

var defaultSpecFiles = []string{
	"openapi.yaml",
	"openapi.yml",
	"openapi.json",
	"swagger.yaml",
	"swagger.yml",
	"swagger.json",
}

func loadSpec(cmd *cli.Command) (*v3high.Document, error) {
	path := cmd.String("file")
	if path == "" {
		path = detectSpecFile()
	}
	if path == "" {
		return nil, fmt.Errorf("no spec file found; use --file or set OWL_SPEC")
	}
	return loadSpecFromPath(path)
}

func detectSpecFile() string {
	dir, err := os.Getwd()
	if err != nil {
		return ""
	}
	for _, name := range defaultSpecFiles {
		candidate := filepath.Join(dir, name)
		if _, err := os.Stat(candidate); err == nil {
			return candidate
		}
	}
	return ""
}

func loadSpecFromPath(path string) (*v3high.Document, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("failed to read spec file %s: %w", path, err)
	}

	absPath, _ := filepath.Abs(path)
	baseDir := filepath.Dir(absPath)

	config := &datamodel.DocumentConfiguration{
		BasePath:            baseDir,
		AllowFileReferences: true,
	}

	doc, err := libopenapi.NewDocumentWithConfiguration(data, config)
	if err != nil {
		return nil, fmt.Errorf("failed to parse spec: %w", err)
	}

	model, buildErr := doc.BuildV3Model()
	if buildErr != nil {
		fmt.Fprintf(os.Stderr, "Warning: some references could not be resolved:\n  %s\n\n", buildErr)
	}
	if model == nil {
		return nil, fmt.Errorf("failed to build v3 model")
	}

	return &model.Model, nil
}
