package main

import (
	"context"
	"encoding/json"
	"fmt"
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
			return runShow(cmd, doc, method, path)
		},
	}
}

func runShow(cmd *cli.Command, doc *v3high.Document, method, path string) error {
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

	format := getOutputFormat(cmd)
	if format != "text" {
		return showStructured(format, method, path, op)
	}

	bold := color.New(color.Bold)
	dim := color.New(color.Faint)
	section := color.New(color.FgCyan, color.Bold)

	// Header
	mc := methodColor(method)
	fmt.Printf("%s %s\n", mc.Sprint(method), bold.Sprint(path))
	if op.Summary != "" {
		fmt.Println(op.Summary)
	}
	if op.Description != "" {
		_, _ = dim.Println(op.Description)
	}
	if len(op.Tags) > 0 {
		fmt.Printf("Tags: %s\n", strings.Join(op.Tags, ", "))
	}
	fmt.Println()

	// Parameters
	if len(op.Parameters) > 0 {
		_, _ = section.Println("Parameters")
		tbl := &table{headers: []string{"NAME", "IN", "TYPE", "REQUIRED", "DESCRIPTION"}}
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
		fmt.Println()
	}

	// Request Body
	if op.RequestBody != nil {
		_, _ = section.Println("Request Body")
		if op.RequestBody.Description != "" {
			_, _ = dim.Println(op.RequestBody.Description)
		}
		if op.RequestBody.Content != nil {
			for contentType, mediaType := range op.RequestBody.Content.FromOldest() {
				fmt.Printf("  Content-Type: %s\n", contentType)
				if mediaType.Schema != nil {
					schema := mediaType.Schema.Schema()
					if schema != nil {
						renderSchema(schema, "    ", make(map[string]bool))
						printExample(schema, "    ")
					}
				}
			}
		}
		fmt.Println()
	}

	// Responses
	if op.Responses != nil && op.Responses.Codes != nil {
		_, _ = section.Println("Responses")
		for code, resp := range op.Responses.Codes.FromOldest() {
			statusColor := color.New(color.FgGreen, color.Bold)
			if strings.HasPrefix(code, "4") || strings.HasPrefix(code, "5") {
				statusColor = color.New(color.FgRed, color.Bold)
			}
			_, _ = statusColor.Printf("  %s", code)
			if resp.Description != "" {
				fmt.Printf(" — %s", resp.Description)
			}
			fmt.Println()
			if resp.Content != nil {
				for contentType, mediaType := range resp.Content.FromOldest() {
					fmt.Printf("    Content-Type: %s\n", contentType)
					if mediaType.Schema != nil {
						schema := mediaType.Schema.Schema()
						if schema != nil {
							renderSchema(schema, "      ", make(map[string]bool))
							printExample(schema, "      ")
						}
					}
				}
			}
		}
	}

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

func renderSchema(schema *base.Schema, indent string, visited map[string]bool) {
	if schema == nil {
		return
	}

	// Circular reference detection
	key := fmt.Sprintf("%p", schema)
	if visited[key] {
		fmt.Printf("%s(circular reference)\n", indent)
		return
	}
	visited[key] = true
	defer delete(visited, key)

	// AllOf
	if len(schema.AllOf) > 0 {
		fmt.Printf("%sallOf:\n", indent)
		for _, sp := range schema.AllOf {
			s := sp.Schema()
			if s != nil {
				renderSchema(s, indent+"  ", visited)
			}
		}
		return
	}

	// OneOf
	if len(schema.OneOf) > 0 {
		fmt.Printf("%soneOf:\n", indent)
		for _, sp := range schema.OneOf {
			s := sp.Schema()
			if s != nil {
				fmt.Printf("%s  ---\n", indent)
				renderSchema(s, indent+"  ", visited)
			}
		}
		return
	}

	// AnyOf
	if len(schema.AnyOf) > 0 {
		fmt.Printf("%sanyOf:\n", indent)
		for _, sp := range schema.AnyOf {
			s := sp.Schema()
			if s != nil {
				fmt.Printf("%s  ---\n", indent)
				renderSchema(s, indent+"  ", visited)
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
				reqMark = " *"
			}
			desc := ""
			if prop.Description != "" {
				desc = "  // " + prop.Description
			}
			switch {
			case propType == "object" && prop.Properties != nil:
				fmt.Printf("%s%s%s: %s%s\n", indent, propName, reqMark, propType, desc)
				renderSchema(prop, indent+"  ", visited)
			case propType == "array" && prop.Items != nil && prop.Items.A != nil:
				itemSchema := prop.Items.A.Schema()
				itemType := "any"
				if itemSchema != nil && len(itemSchema.Type) > 0 {
					itemType = strings.Join(itemSchema.Type, "|")
				}
				fmt.Printf("%s%s%s: []%s%s\n", indent, propName, reqMark, itemType, desc)
				if itemSchema != nil && itemSchema.Properties != nil {
					renderSchema(itemSchema, indent+"  ", visited)
				}
			default:
				format := ""
				if prop.Format != "" {
					format = "(" + prop.Format + ")"
				}
				fmt.Printf("%s%s%s: %s%s%s\n", indent, propName, reqMark, propType, format, desc)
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
			fmt.Printf("%s[]%s\n", indent, itemType)
			if itemSchema.Properties != nil {
				renderSchema(itemSchema, indent+"  ", visited)
			}
		}
		return
	}

	// Primitive
	format := ""
	if schema.Format != "" {
		format = "(" + schema.Format + ")"
	}
	fmt.Printf("%s%s%s\n", indent, typeName, format)
}

func printExample(schema *base.Schema, indent string) {
	if schema == nil || schema.Example == nil {
		return
	}
	var val any
	if err := schema.Example.Decode(&val); err != nil {
		return
	}
	jsonBytes, err := json.MarshalIndent(val, indent, "  ")
	if err != nil {
		return
	}
	dim := color.New(color.Faint)
	_, _ = dim.Printf("%sExample:\n", indent)
	fmt.Printf("%s%s\n", indent, string(jsonBytes))
}

func showStructured(format, method, path string, op *v3high.Operation) error {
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
	fmt.Println(string(out))
	return nil
}
