package main

import (
	"strings"

	v3high "github.com/pb33f/libopenapi/datamodel/high/v3"
)

type methodOp struct {
	method string
	op     *v3high.Operation
}

func getOperations(p *v3high.PathItem) []*v3high.Operation {
	var ops []*v3high.Operation
	for _, op := range []struct {
		method string
		op     *v3high.Operation
	}{
		{"GET", p.Get},
		{"POST", p.Post},
		{"PUT", p.Put},
		{"DELETE", p.Delete},
		{"PATCH", p.Patch},
		{"HEAD", p.Head},
		{"OPTIONS", p.Options},
		{"TRACE", p.Trace},
	} {
		if op.op != nil {
			ops = append(ops, op.op)
		}
	}
	return ops
}

func getMethodOperations(p *v3high.PathItem) []methodOp {
	var ops []methodOp
	for _, pair := range []struct {
		method string
		op     *v3high.Operation
	}{
		{"GET", p.Get},
		{"POST", p.Post},
		{"PUT", p.Put},
		{"DELETE", p.Delete},
		{"PATCH", p.Patch},
		{"HEAD", p.Head},
		{"OPTIONS", p.Options},
		{"TRACE", p.Trace},
	} {
		if pair.op != nil {
			ops = append(ops, methodOp{method: pair.method, op: pair.op})
		}
	}
	return ops
}

func containsTag(tags []string, target string) bool {
	for _, t := range tags {
		if strings.EqualFold(t, target) {
			return true
		}
	}
	return false
}
