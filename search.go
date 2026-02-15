package main

import (
	"context"
	"fmt"
	"io"
	"os"
	"strings"

	"github.com/fatih/color"
	v3high "github.com/pb33f/libopenapi/datamodel/high/v3"
	"github.com/urfave/cli/v3"
)

func searchCommand() *cli.Command {
	return &cli.Command{
		Name:      "search",
		Usage:     "Search endpoints by keyword",
		ArgsUsage: "<keyword>",
		Flags: []cli.Flag{
			&cli.BoolFlag{
				Name:    "path",
				Aliases: []string{"p"},
				Usage:   "Search paths only",
			},
			&cli.BoolFlag{
				Name:    "desc",
				Aliases: []string{"d"},
				Usage:   "Search summary/description only",
			},
		},
		Action: func(ctx context.Context, cmd *cli.Command) error {
			args := cmd.Args()
			if args.Len() < 1 {
				return fmt.Errorf("keyword required")
			}
			doc, err := loadSpec(cmd)
			if err != nil {
				return err
			}
			return runSearch(os.Stdout, doc, getOutputFormat(cmd), args.First(), cmd.Bool("path"), cmd.Bool("desc"))
		},
	}
}

type searchResult struct {
	matchType string
	method    string
	path      string
	summary   string
}

func runSearch(w io.Writer, doc *v3high.Document, format, keyword string, pathOnly, descOnly bool) error {
	kw := strings.ToLower(keyword)

	var results []searchResult

	if doc.Paths == nil {
		return nil
	}

	for path, pathItem := range doc.Paths.PathItems.FromOldest() {
		for _, mo := range getMethodOperations(pathItem) {
			switch {
			case !pathOnly && !descOnly:
				addMatches(&results, mo, path, kw)
			case pathOnly:
				if strings.Contains(strings.ToLower(path), kw) {
					results = append(results, searchResult{"[Path]", mo.method, path, mo.op.Summary})
				}
			case descOnly:
				if strings.Contains(strings.ToLower(mo.op.Summary), kw) {
					results = append(results, searchResult{"[Summary]", mo.method, path, mo.op.Summary})
				}
				if strings.Contains(strings.ToLower(mo.op.Description), kw) {
					results = append(results, searchResult{"[Description]", mo.method, path, mo.op.Summary})
				}
			}
		}
	}

	if format != "text" {
		var data []map[string]any
		for _, r := range results {
			data = append(data, map[string]any{
				"match":   r.matchType,
				"method":  r.method,
				"path":    r.path,
				"summary": r.summary,
			})
		}
		return printStructured(w, format, data)
	}

	highlight := color.New(color.FgYellow, color.Bold)
	tbl := &table{writer: w, headers: []string{"MATCH", "METHOD", "PATH", "SUMMARY"}}
	for _, r := range results {
		m := methodColor(r.method).Sprint(r.method)
		p := highlightKeyword(r.path, keyword, highlight)
		summary := highlightKeyword(r.summary, keyword, highlight)
		matchType := highlightKeyword(r.matchType, keyword, highlight)
		tbl.addRow(matchType, m, p, summary)
	}
	tbl.print()
	return nil
}

func addMatches(results *[]searchResult, mo methodOp, path, kw string) {
	if strings.Contains(strings.ToLower(path), kw) {
		*results = append(*results, searchResult{"[Path]", mo.method, path, mo.op.Summary})
		return // avoid duplicate for same endpoint
	}
	if strings.Contains(strings.ToLower(mo.op.Summary), kw) {
		*results = append(*results, searchResult{"[Summary]", mo.method, path, mo.op.Summary})
		return
	}
	if strings.Contains(strings.ToLower(mo.op.Description), kw) {
		*results = append(*results, searchResult{"[Description]", mo.method, path, mo.op.Summary})
		return
	}
	// Search parameters
	for _, param := range mo.op.Parameters {
		if strings.Contains(strings.ToLower(param.Name), kw) {
			*results = append(*results, searchResult{"[Param]", mo.method, path, mo.op.Summary})
			return
		}
	}
	// Search request body properties
	if mo.op.RequestBody != nil && mo.op.RequestBody.Content != nil {
		for _, mediaType := range mo.op.RequestBody.Content.FromOldest() {
			if mediaType.Schema != nil {
				schema := mediaType.Schema.Schema()
				if schema != nil && schema.Properties != nil {
					for propName := range schema.Properties.FromOldest() {
						if strings.Contains(strings.ToLower(propName), kw) {
							*results = append(*results, searchResult{"[ReqBody]", mo.method, path, mo.op.Summary})
							return
						}
					}
				}
			}
		}
	}
}

func highlightKeyword(s, keyword string, c *color.Color) string {
	if keyword == "" {
		return s
	}
	lower := strings.ToLower(s)
	kw := strings.ToLower(keyword)
	kwLen := len(kw)
	var b strings.Builder
	pos := 0
	for {
		idx := strings.Index(lower[pos:], kw)
		if idx < 0 {
			b.WriteString(s[pos:])
			break
		}
		b.WriteString(s[pos : pos+idx])
		b.WriteString(c.Sprint(s[pos+idx : pos+idx+kwLen]))
		pos += idx + kwLen
	}
	return b.String()
}
