package main

import "fmt"

var testMarkdown = "# Hello world\n\nThis is some markdown with *bold* text.\n\n## How to print hello world in javascript:\n\n```\nconsole.log('Hello world');\n```\n\n"

func main() {
	fmt.Println("hello from markdown")

	ast := NewAst()
	ast.Parse(testMarkdown)
	ast.Print()
}
