package main

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"regexp"
	"strings"

	"github.com/fatih/color"
	"github.com/pb33f/libopenapi/datamodel/high/base"
	v3high "github.com/pb33f/libopenapi/datamodel/high/v3"
	"github.com/urfave/cli/v3"
	"go.yaml.in/yaml/v4"
)

func showCommand() *cli.Command {
	return &cli.Command{
		Name:      "show",
		Usage:     "Show operation details",
		ArgsUsage: "<METHOD> <PATH>",
		Action: func(ctx context.Context, cmd *cli.Command) error {
			args := cmd.Args()
			if args.Len() < 2 {
				return fmt.Errorf("usage: owl show <METHOD> <PATH>")
			}
			method := strings.ToUpper(args.Get(0))
			path := args.Get(1)

			doc, err := loadSpec(cmd)
			if err != nil {
				return err
			}
			return runShow(os.Stdout, doc, getOutputFormat(cmd), method, path)
		},
	}
}

func runShow(w io.Writer, doc *v3high.Document, format, method, path string) error {
	if doc.Paths == nil {
		return fmt.Errorf("no paths defined")
	}

	pathItem := doc.Paths.PathItems.GetOrZero(path)
	if pathItem == nil {
		return fmt.Errorf("path %s not found", path)
	}

	op := getOperationByMethod(pathItem, method)
	if op == nil {
		return fmt.Errorf("%s %s not found", method, path)
	}

	if format != "text" {
		return showStructured(w, format, method, path, op)
	}

	bold := color.New(color.Bold)
	dim := color.New(color.Faint)
	section := color.New(color.FgCyan, color.Bold)

	// Header
	mc := methodColor(method)
	_, _ = fmt.Fprintf(w, "%s %s\n", mc.Sprint(method), bold.Sprint(path))
	if op.Summary != "" {
		_, _ = fmt.Fprintln(w, op.Summary)
	}
	if op.Description != "" {
		_, _ = dim.Fprintln(w, op.Description)
	}
	if len(op.Tags) > 0 {
		_, _ = fmt.Fprintf(w, "Tags: %s\n", strings.Join(op.Tags, ", "))
	}
	_, _ = fmt.Fprintln(w)

	// Parameters
	if len(op.Parameters) > 0 {
		_, _ = section.Fprintln(w, "Parameters")
		tbl := &table{writer: w, headers: []string{"NAME", "IN", "TYPE", "REQUIRED", "DESCRIPTION"}}
		for _, p := range op.Parameters {
			typeName := ""
			if p.Schema != nil {
				s := p.Schema.Schema()
				if s != nil && len(s.Type) > 0 {
					typeName = strings.Join(s.Type, "|")
				}
			}
			req := ""
			if p.Required != nil && *p.Required {
				req = "yes"
			}
			tbl.addRow(p.Name, p.In, typeName, req, p.Description)
		}
		tbl.print()
		_, _ = fmt.Fprintln(w)
	}

	var examples []exampleEntry

	// Request Body
	if op.RequestBody != nil {
		_, _ = section.Fprintln(w, "Request Body")
		if op.RequestBody.Description != "" {
			_, _ = dim.Fprintln(w, op.RequestBody.Description)
		}
		if op.RequestBody.Content != nil {
			for contentType, mediaType := range op.RequestBody.Content.FromOldest() {
				_, _ = fmt.Fprintf(w, "  Content-Type: %s\n", contentType)
				if mediaType.Schema != nil {
					schema := mediaType.Schema.Schema()
					if schema != nil {
						renderSchema(w, schema, "    ", make(map[string]bool))
						if val, ok := decodeExample(schema); ok {
							examples = append(examples, exampleEntry{label: "Request Body (" + contentType + ")", value: val})
						}
					}
				}
			}
		}
		_, _ = fmt.Fprintln(w)
	}

	// Responses
	if op.Responses != nil && op.Responses.Codes != nil {
		_, _ = section.Fprintln(w, "Responses")
		for code, resp := range op.Responses.Codes.FromOldest() {
			statusColor := color.New(color.FgGreen, color.Bold)
			if strings.HasPrefix(code, "3") {
				statusColor = color.New(color.FgYellow, color.Bold)
			} else if strings.HasPrefix(code, "4") || strings.HasPrefix(code, "5") {
				statusColor = color.New(color.FgRed, color.Bold)
			}
			_, _ = statusColor.Fprintf(w, "  %s", code)
			if resp.Description != "" {
				_, _ = fmt.Fprintf(w, " — %s", resp.Description)
			}
			_, _ = fmt.Fprintln(w)
			if resp.Content != nil {
				for contentType, mediaType := range resp.Content.FromOldest() {
					_, _ = fmt.Fprintf(w, "    Content-Type: %s\n", contentType)
					if mediaType.Schema != nil {
						schema := mediaType.Schema.Schema()
						if schema != nil {
							renderSchema(w, schema, "      ", make(map[string]bool))
							if val, ok := decodeExample(schema); ok {
								examples = append(examples, exampleEntry{label: code + " Response", value: val})
							}
						}
					}
				}
			}
		}
	}

	printExamples(w, examples)

	return nil
}

func getOperationByMethod(p *v3high.PathItem, method string) *v3high.Operation {
	switch method {
	case "GET":
		return p.Get
	case "POST":
		return p.Post
	case "PUT":
		return p.Put
	case "DELETE":
		return p.Delete
	case "PATCH":
		return p.Patch
	case "HEAD":
		return p.Head
	case "OPTIONS":
		return p.Options
	case "TRACE":
		return p.Trace
	}
	return nil
}

var (
	schemaPropName = color.New(color.Bold)
	schemaTypeName = color.New(color.FgCyan)
	schemaRequired = color.New(color.FgRed, color.Bold)
	schemaComment  = color.New(color.Faint)
	schemaFormat   = color.New(color.Faint)
)

func renderSchema(w io.Writer, schema *base.Schema, indent string, visited map[string]bool) {
	if schema == nil {
		return
	}

	// Circular reference detection
	key := fmt.Sprintf("%p", schema)
	if visited[key] {
		_, _ = fmt.Fprintf(w, "%s(circular reference)\n", indent)
		return
	}
	visited[key] = true
	defer delete(visited, key)

	// AllOf
	if len(schema.AllOf) > 0 {
		_, _ = fmt.Fprintf(w, "%s%s:\n", indent, schemaTypeName.Sprint("allOf"))
		for _, sp := range schema.AllOf {
			s := sp.Schema()
			if s != nil {
				renderSchema(w, s, indent+"  ", visited)
			}
		}
		return
	}

	// OneOf
	if len(schema.OneOf) > 0 {
		_, _ = fmt.Fprintf(w, "%s%s:\n", indent, schemaTypeName.Sprint("oneOf"))
		for _, sp := range schema.OneOf {
			s := sp.Schema()
			if s != nil {
				_, _ = fmt.Fprintf(w, "%s  ---\n", indent)
				renderSchema(w, s, indent+"  ", visited)
			}
		}
		return
	}

	// AnyOf
	if len(schema.AnyOf) > 0 {
		_, _ = fmt.Fprintf(w, "%s%s:\n", indent, schemaTypeName.Sprint("anyOf"))
		for _, sp := range schema.AnyOf {
			s := sp.Schema()
			if s != nil {
				_, _ = fmt.Fprintf(w, "%s  ---\n", indent)
				renderSchema(w, s, indent+"  ", visited)
			}
		}
		return
	}

	typeName := "object"
	if len(schema.Type) > 0 {
		typeName = strings.Join(schema.Type, "|")
	}

	// Object with properties
	if schema.Properties != nil {
		required := make(map[string]bool)
		for _, r := range schema.Required {
			required[r] = true
		}
		for propName, propProxy := range schema.Properties.FromOldest() {
			prop := propProxy.Schema()
			if prop == nil {
				continue
			}
			propType := "any"
			if len(prop.Type) > 0 {
				propType = strings.Join(prop.Type, "|")
			}
			reqMark := ""
			if required[propName] {
				reqMark = schemaRequired.Sprint(" *")
			}
			desc := ""
			if prop.Description != "" {
				desc = schemaComment.Sprint("  // " + prop.Description)
			}
			coloredName := schemaPropName.Sprint(propName)
			switch {
			case propType == "object" && prop.Properties != nil:
				_, _ = fmt.Fprintf(w, "%s%s%s: %s%s\n", indent, coloredName, reqMark, schemaTypeName.Sprint(propType), desc)
				renderSchema(w, prop, indent+"  ", visited)
			case propType == "array" && prop.Items != nil && prop.Items.A != nil:
				itemSchema := prop.Items.A.Schema()
				itemType := "any"
				if itemSchema != nil && len(itemSchema.Type) > 0 {
					itemType = strings.Join(itemSchema.Type, "|")
				}
				_, _ = fmt.Fprintf(w, "%s%s%s: %s%s\n", indent, coloredName, reqMark, schemaTypeName.Sprint("[]"+itemType), desc)
				if itemSchema != nil && itemSchema.Properties != nil {
					renderSchema(w, itemSchema, indent+"  ", visited)
				}
			default:
				format := ""
				if prop.Format != "" {
					format = schemaFormat.Sprint("(" + prop.Format + ")")
				}
				_, _ = fmt.Fprintf(w, "%s%s%s: %s%s%s\n", indent, coloredName, reqMark, schemaTypeName.Sprint(propType), format, desc)
			}
		}
		return
	}

	// Array
	if typeName == "array" && schema.Items != nil && schema.Items.A != nil {
		itemSchema := schema.Items.A.Schema()
		if itemSchema != nil {
			itemType := "any"
			if len(itemSchema.Type) > 0 {
				itemType = strings.Join(itemSchema.Type, "|")
			}
			_, _ = fmt.Fprintf(w, "%s%s\n", indent, schemaTypeName.Sprint("[]"+itemType))
			if itemSchema.Properties != nil {
				renderSchema(w, itemSchema, indent+"  ", visited)
			}
		}
		return
	}

	// Primitive
	format := ""
	if schema.Format != "" {
		format = schemaFormat.Sprint("(" + schema.Format + ")")
	}
	_, _ = fmt.Fprintf(w, "%s%s%s\n", indent, schemaTypeName.Sprint(typeName), format)
}

type exampleEntry struct {
	label string
	value any
}

func decodeExample(schema *base.Schema) (any, bool) {
	if schema == nil || schema.Example == nil {
		return nil, false
	}
	var val any
	if err := schema.Example.Decode(&val); err != nil {
		return nil, false
	}
	return val, true
}

func printExamples(w io.Writer, examples []exampleEntry) {
	if len(examples) == 0 {
		return
	}
	section := color.New(color.FgCyan, color.Bold)
	bold := color.New(color.Bold)

	_, _ = fmt.Fprintln(w)
	_, _ = section.Fprintln(w, "Examples")
	for i, e := range examples {
		_, _ = bold.Fprintf(w, "%s:\n", e.label)
		jsonBytes, err := json.MarshalIndent(e.value, "", "  ")
		if err != nil {
			continue
		}
		_, _ = fmt.Fprintln(w, colorizeJSON(string(jsonBytes)))
		if i < len(examples)-1 {
			_, _ = fmt.Fprintln(w)
		}
	}
}

var jsonTokenRe = regexp.MustCompile(`("(?:\\.|[^"\\])*")\s*:|("(?:\\.|[^"\\])*")|(true|false|null)|(-?\d+(?:\.\d+)?(?:[eE][+-]?\d+)?)`)

func colorizeJSON(s string) string {
	keyColor := color.New(color.FgCyan)
	strColor := color.New(color.FgGreen)
	numColor := color.New(color.FgYellow)
	boolColor := color.New(color.FgMagenta)

	return jsonTokenRe.ReplaceAllStringFunc(s, func(match string) string {
		switch {
		case strings.HasSuffix(match, ":"):
			// key: value — colorize the key part
			key := strings.TrimSuffix(match, ":")
			return keyColor.Sprint(key) + ":"
		case strings.HasPrefix(match, `"`):
			return strColor.Sprint(match)
		case match == "true" || match == "false" || match == "null":
			return boolColor.Sprint(match)
		default:
			return numColor.Sprint(match)
		}
	})
}

func showStructured(w io.Writer, format, method, path string, op *v3high.Operation) error {
	data := map[string]any{
		"method":      method,
		"path":        path,
		"summary":     op.Summary,
		"description": op.Description,
		"tags":        op.Tags,
	}

	if len(op.Parameters) > 0 {
		var params []map[string]any
		for _, p := range op.Parameters {
			pm := map[string]any{
				"name": p.Name,
				"in":   p.In,
			}
			if p.Description != "" {
				pm["description"] = p.Description
			}
			if p.Required != nil {
				pm["required"] = *p.Required
			}
			params = append(params, pm)
		}
		data["parameters"] = params
	}

	var out []byte
	var err error
	switch format {
	case "json":
		out, err = json.MarshalIndent(data, "", "  ")
	case "yaml":
		out, err = yaml.Marshal(data)
	}
	if err != nil {
		return err
	}
	_, _ = fmt.Fprintln(w, string(out))
	return nil
}
