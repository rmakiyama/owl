package main

import (
	"context"
	"io"
	"os"
	"strings"

	v3high "github.com/pb33f/libopenapi/datamodel/high/v3"
	"github.com/urfave/cli/v3"
)

func lsCommand() *cli.Command {
	return &cli.Command{
		Name:  "ls",
		Usage: "List all endpoints",
		Flags: []cli.Flag{
			&cli.StringFlag{
				Name:    "tag",
				Aliases: []string{"t"},
				Usage:   "Filter by tag",
			},
		},
		Action: func(ctx context.Context, cmd *cli.Command) error {
			doc, err := loadSpec(cmd)
			if err != nil {
				return err
			}
			return runLs(os.Stdout, doc, getOutputFormat(cmd), cmd.String("tag"))
		},
	}
}

func runLs(w io.Writer, doc *v3high.Document, format, tagFilter string) error {
	type endpoint struct {
		method  string
		path    string
		tags    string
		summary string
	}
	var endpoints []endpoint

	if doc.Paths != nil {
		for path, pathItem := range doc.Paths.PathItems.FromOldest() {
			for _, mo := range getMethodOperations(pathItem) {
				if tagFilter != "" && !containsTag(mo.op.Tags, tagFilter) {
					continue
				}
				endpoints = append(endpoints, endpoint{
					method:  mo.method,
					path:    path,
					tags:    strings.Join(mo.op.Tags, ", "),
					summary: mo.op.Summary,
				})
			}
		}
	}

	if format != "text" {
		var data []map[string]any
		for _, ep := range endpoints {
			data = append(data, map[string]any{
				"method":  ep.method,
				"path":    ep.path,
				"tags":    ep.tags,
				"summary": ep.summary,
			})
		}
		return printStructured(w, format, data)
	}

	tbl := &table{writer: w, headers: []string{"METHOD", "PATH", "TAGS", "SUMMARY"}}
	for _, ep := range endpoints {
		m := methodColor(ep.method).Sprint(ep.method)
		tbl.addRow(m, ep.path, ep.tags, ep.summary)
	}
	tbl.print()
	return nil
}
