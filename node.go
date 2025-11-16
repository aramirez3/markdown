package main

import "strings"

type Node struct {
	Token      string
	Text       string
	HtmlTag    string
	Attributes []Attribute
	Next       *Node
}

type Attribute struct {
	Attr  string
	Value string
}

const (
	h1 = "h1"
)

func newNode(text string) *Node {
	return &Node{
		Token: getToken(text),
	}
}

func getToken(text string) string {
	tokenType := text
	for {
		if strings.HasPrefix(text, "#") {
			tokenType = h1
			break
		}
		if strings.HasPrefix(text, "*") {

		}
	}

	return tokenType
}

func tokenToHtml(token string) string {
	return ""
}
