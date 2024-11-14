package main

import (
	"fmt"
	"strings"

	"github.com/google/uuid"
)

type LI struct {
	name     string
	quantity int
}

type Node struct {
	ID   string
	data LI
	dot  Dot
}

type AWSet struct {
	name  string
	ID    string
	nodes map[string]Node
	cc    *CC
}

func NewAWSet(name string) *AWSet {
	ID := uuid.New().String()
	return &AWSet{
		name:  name,
		ID:    ID,
		nodes: make(map[string]Node),
		cc:    NewCasualContext(ID),
	}
}

func (s *AWSet) Add(data LI) {
	next := s.cc.Next()
	node := Node{
		ID:   next.ID,
		data: data,
		dot:  next,
	}
	s.nodes[node.data.name] = node
}

func (s *AWSet) Remove(ID string) {
	delete(s.nodes, ID)
}

func (s *AWSet) Elements() []LI {
	elements := []LI{}
	for _, node := range s.nodes {
		elements = append(elements, node.data)
	}
	return elements
}

func (s *AWSet) Merge(other *AWSet) {
	nodes := reunion([]map[string]Node{
		intersect(s.nodes, other.nodes),
		f(s.nodes, other.cc),
		f(other.nodes, s.cc),
	})
	s.nodes = nodes
	s.cc.Merge(other.cc)
}

func f(nodes map[string]Node, causality *CC) map[string]Node {
	nn := make(map[string]Node)

	for i, n := range nodes {
		if !causality.Contains(n.dot) {
			nn[i] = n
		}
	}

	return nn
}

func intersect(a map[string]Node, b map[string]Node) map[string]Node {
	nn := make(map[string]Node)

	for i, n := range a {
		if _, ok := b[i]; ok {
			nn[i] = n
		}
	}

	return nn
}

func reunion(maps []map[string]Node) map[string]Node {
	nn := make(map[string]Node)

	for _, m := range maps {
		for i, n := range m {
			nn[i] = n
		}
	}

	return nn
}

func (s *AWSet) String() string {
	var sb strings.Builder
	sb.WriteString("{    \033[91m")
	sb.WriteString(s.name)
	sb.WriteString(",   ")
	sb.WriteString(s.ID)
	sb.WriteString("\033[39m\n")
	for _, node := range s.nodes {
		sb.WriteString("     (")
		sb.WriteString(node.data.name)
		sb.WriteString(", ")
		sb.WriteString(fmt.Sprintf("%d", node.data.quantity))
		sb.WriteString("),\n")
	}
	sb.WriteString("\n     ")
	sb.WriteString(s.cc.String())
	sb.WriteString("\n}")

	return sb.String()
}
