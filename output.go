package main

import (
	"encoding/json"
	"fmt"
	"io"
	"regexp"
	"strings"

	"github.com/fatih/color"
	"github.com/urfave/cli/v3"
	"go.yaml.in/yaml/v4"
)

var ansiRegexp = regexp.MustCompile(`\x1b\[[0-9;]*m`)

func stripAnsi(s string) string {
	return ansiRegexp.ReplaceAllString(s, "")
}

func visibleLen(s string) int {
	return len(stripAnsi(s))
}

func padRight(s string, width int) string {
	vl := visibleLen(s)
	if vl >= width {
		return s
	}
	return s + strings.Repeat(" ", width-vl)
}

type table struct {
	writer  io.Writer
	headers []string
	rows    [][]string
}

func (t *table) addRow(cols ...string) {
	t.rows = append(t.rows, cols)
}

func (t *table) print() {
	widths := make([]int, len(t.headers))
	for i, h := range t.headers {
		widths[i] = len(h)
	}
	for _, row := range t.rows {
		for i, col := range row {
			if i < len(widths) && visibleLen(col) > widths[i] {
				widths[i] = visibleLen(col)
			}
		}
	}

	bold := color.New(color.Bold)
	parts := make([]string, len(t.headers))
	for i, h := range t.headers {
		parts[i] = padRight(h, widths[i])
	}
	_, _ = bold.Fprintln(t.writer, strings.Join(parts, "  "))

	for _, row := range t.rows {
		parts := make([]string, len(t.headers))
		for i := range t.headers {
			val := ""
			if i < len(row) {
				val = row[i]
			}
			parts[i] = padRight(val, widths[i])
		}
		_, _ = fmt.Fprintln(t.writer, strings.Join(parts, "  "))
	}
}

func methodColor(method string) *color.Color {
	switch strings.ToUpper(method) {
	case "GET":
		return color.New(color.FgGreen, color.Bold)
	case "POST":
		return color.New(color.FgBlue, color.Bold)
	case "PUT":
		return color.New(color.FgYellow, color.Bold)
	case "DELETE":
		return color.New(color.FgRed, color.Bold)
	case "PATCH":
		return color.New(color.FgCyan, color.Bold)
	default:
		return color.New(color.Bold)
	}
}

func getOutputFormat(cmd *cli.Command) string {
	f := cmd.String("output")
	switch strings.ToLower(f) {
	case "json", "yaml":
		return strings.ToLower(f)
	default:
		return "text"
	}
}

func printStructured(w io.Writer, format string, data []map[string]any) error {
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
	_, err = fmt.Fprintln(w, string(out))
	return err
}
