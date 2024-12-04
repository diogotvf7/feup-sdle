package crdts

import (
	"fmt"
	"strings"

	"github.com/google/uuid"
)

type Item struct {
	name    string
	Counter *PNCounter
	dot     Dot
}

type ShoppingList struct { // Causal AWSet
	Name    string
	Id string
	nodes   map[string]Item
	cc      *CC
}

func NewAWSet(name string) *ShoppingList {
	id := uuid.New().String()

	return &ShoppingList{
		Name:    name,
		Id:      id,
		nodes:   make(map[string]Item),
		cc:      NewCasualContext(id),
	}
}

func NewAwSetWithId(name string, id string) *ShoppingList {
	return &ShoppingList{
		Name : name, 
		Id   : id,
		nodes:   make(map[string]Item),
		cc:      NewCasualContext(id),
	}
}

func (s *ShoppingList) Add(name string, quantity int) {
	next := s.cc.Next()
	item := Item{
		name:    name,
		Counter: NewPNCounter(quantity),
		dot:     next,
	}
	s.nodes[item.name] = item
}

func (s *ShoppingList) Remove(key string) {
	delete(s.nodes, key)
}

func (s *ShoppingList) Increment(key string, quantity int) {
	if _, ok := s.nodes[key]; ok {
		s.nodes[key].Counter.Inc(s.Id, quantity)
	}
}

func (s *ShoppingList) Decrement(key string, quantity int) {
	if _, ok := s.nodes[key]; ok {
		s.nodes[key].Counter.Dec(s.Id, quantity)
	}
}

func (s *ShoppingList) Quantity(key string) int {
	if _, ok := s.nodes[key]; ok {
		return s.nodes[key].Counter.Value()
	}
	return 0
}

func (s *ShoppingList) Elements() []Item {
	elements := []Item{}
	for _, node := range s.nodes {
		elements = append(elements, node)
	}
	return elements
}

func (s *ShoppingList) Merge(other *ShoppingList) {
	nodes := reunion([]map[string]Item{
		intersect(s.nodes, other.nodes),
		f(s.nodes, other.cc),
		f(other.nodes, s.cc),
	})
	s.nodes = nodes
	s.cc.Merge(other.cc)
}

func f(nodes map[string]Item, causality *CC) map[string]Item {
	nn := make(map[string]Item)

	for i, n := range nodes {
		if !causality.Contains(n.dot) {
			nn[i] = n
		}
	}

	return nn
}

func intersect(a map[string]Item, b map[string]Item) map[string]Item {
	nn := make(map[string]Item)

	for i, n := range a {
		if _, ok := b[i]; ok {
			nn[i] = n
		}
	}

	return nn
}

func reunion(maps []map[string]Item) map[string]Item {
	nn := make(map[string]Item)

	for _, m := range maps {
		for i, n := range m {
			nn[i] = n
		}
	}

	return nn
}

func (item Item) Name() string {
	return item.name
}

func (s *ShoppingList) String() string {
	var sb strings.Builder
	sb.WriteString("{    \033[91m")
	sb.WriteString(s.Id)
	sb.WriteString("\033[39m\n")
	for _, node := range s.nodes {
		sb.WriteString("     (")
		sb.WriteString(node.name)
		sb.WriteString(", ")
		sb.WriteString(fmt.Sprintf("%d", node.Counter.Value()))
		sb.WriteString("),\n")
	}
	sb.WriteString("\n     ")
	sb.WriteString(s.cc.String())
	sb.WriteString("\n}")

	return sb.String()
}
