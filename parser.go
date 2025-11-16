package main

import (
	"fmt"
	"html/template"
	"strings"
)

func (a *ast) Parse(md string) template.HTML {
	a.markownToAst(md)
	fmt.Printf("ast %+v\n", a)
	return template.HTML(md)
}

func (a *ast) markownToAst(md string) {
	blocks := strings.Split(md, "\n\n")
	fmt.Printf("%d lines\n", len(blocks))
	for _, line := range blocks {
		node := newNode(line)
		a.Push(node)
	}
	fmt.Printf("ast: %+v\n", a)
}
