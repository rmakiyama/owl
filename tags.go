package main

import (
	"context"
	"fmt"
	"io"
	"os"

	v3high "github.com/pb33f/libopenapi/datamodel/high/v3"
	"github.com/urfave/cli/v3"
)

func tagsCommand() *cli.Command {
	return &cli.Command{
		Name:  "tags",
		Usage: "List all tags with endpoint counts",
		Action: func(ctx context.Context, cmd *cli.Command) error {
			doc, err := loadSpec(cmd)
			if err != nil {
				return err
			}
			return runTags(os.Stdout, doc, getOutputFormat(cmd))
		},
	}
}

func runTags(w io.Writer, doc *v3high.Document, format string) error {
	type tagInfo struct {
		count       int
		description string
	}
	tagMap := make(map[string]*tagInfo)

	// Collect declared tags in order
	var declaredOrder []string
	for _, t := range doc.Tags {
		declaredOrder = append(declaredOrder, t.Name)
		tagMap[t.Name] = &tagInfo{description: t.Description}
	}

	// Walk all operations and count tags
	if doc.Paths != nil {
		for _, pathItem := range doc.Paths.PathItems.FromOldest() {
			for _, op := range getOperations(pathItem) {
				for _, tag := range op.Tags {
					if _, ok := tagMap[tag]; !ok {
						declaredOrder = append(declaredOrder, tag)
						tagMap[tag] = &tagInfo{}
					}
					tagMap[tag].count++
				}
			}
		}
	}

	if format != "text" {
		var data []map[string]any
		for _, name := range declaredOrder {
			info := tagMap[name]
			data = append(data, map[string]any{
				"tag":         name,
				"endpoints":   info.count,
				"description": info.description,
			})
		}
		return printStructured(w, format, data)
	}

	tbl := &table{writer: w, headers: []string{"TAG", "ENDPOINTS", "DESCRIPTION"}}
	for _, name := range declaredOrder {
		info := tagMap[name]
		tbl.addRow(name, fmt.Sprintf("%d", info.count), info.description)
	}
	tbl.print()
	return nil
}
