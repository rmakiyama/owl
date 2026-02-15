package main

import (
	"context"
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
			return runLs(cmd, doc)
		},
	}
}

func runLs(cmd *cli.Command, doc *v3high.Document) error {
	tagFilter := cmd.String("tag")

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

	format := getOutputFormat(cmd)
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
		return printStructured(format, data)
	}

	tbl := &table{headers: []string{"METHOD", "PATH", "TAGS", "SUMMARY"}}
	for _, ep := range endpoints {
		m := methodColor(ep.method).Sprint(ep.method)
		tbl.addRow(m, ep.path, ep.tags, ep.summary)
	}
	tbl.print()
	return nil
}
