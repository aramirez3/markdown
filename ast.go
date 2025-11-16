package main

import "fmt"

type ast struct {
	Head *Node
}

func NewAst() *ast {
	return &ast{
		Head: nil,
	}
}

func (a *ast) Push(node *Node) {
	if a.Head != nil {
		node.Next = a.Head
	}
	a.SetHead(node)
}

func (a *ast) Pop() *Node {
	if a.Head == nil {
		return nil
	}
	current := a.Head
	a.Head = current.Next
	return current
}

func (a *ast) SetHead(node *Node) {
	node.Next = a.Head
	a.Head = node
}

func (a *ast) GetHead() *Node {
	return a.Head
}

func (a *ast) Print() {
	current := a.Head
	for {
		if current == nil {
			break
		}
		fmt.Printf("%+v\n", current)
		current = current.Next
	}
}
