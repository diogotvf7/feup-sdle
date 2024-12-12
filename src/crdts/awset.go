package crdts

import (
	"fmt"
	"strings"

	"github.com/google/uuid"
)

type Item struct {
	Name    string
	Counter *PNCounter
	Dot     Dot
}

type ShoppingList struct { // Causal AWSet
	Name    string
	Id string
	Nodes   map[string]Item
	Cc      *CC
	Hint    int
}


//TODO ADD FINISHED 
func NewAWSet(name string, userId string) *ShoppingList {
	id := uuid.New().String()

	return &ShoppingList{
		Name:    name,
		Id:      id,
		Nodes:   make(map[string]Item),
		Cc:      NewCasualContext(userId),
		Hint:    -1,
	}
}

func NewAwSetWithId(name string, id string, userId string) *ShoppingList {
	return &ShoppingList{
		Name : name, 
		Id   : id,
		Nodes:   make(map[string]Item),
		Cc:      NewCasualContext(userId),
		Hint:    -1,
	}
}

func (sl *ShoppingList) NewHintedShoppingList(port int) *ShoppingList {
	copy := &ShoppingList{
		Name: sl.Name,
		Id: sl.Id,
		Nodes: sl.Nodes,
		Cc: sl.Cc,
		Hint: port,
	}
	return copy
}


func (s *ShoppingList) Add(name string, quantity int) {
	next := s.Cc.Next()
	item := Item{
		Name:    name,
		Counter: NewPNCounter(quantity),
		Dot:     next,
	}
	s.Nodes[item.Name] = item
}

func (s *ShoppingList) Remove(key string) {
	delete(s.Nodes, key)
}

func (s *ShoppingList) Increment(key string, quantity int) {
	if _, ok := s.Nodes[key]; ok {
		s.Nodes[key].Counter.Inc(s.Id, quantity)
	}
}

func (s *ShoppingList) Decrement(key string, quantity int) {
	if _, ok := s.Nodes[key]; ok {
		s.Nodes[key].Counter.Dec(s.Id, quantity)
	}
}

func (s *ShoppingList) Quantity(key string) int {
	if _, ok := s.Nodes[key]; ok {
		return s.Nodes[key].Counter.Value()
	}
	return 0
}

func (s *ShoppingList) Elements() []Item {
	elements := []Item{}
	for _, node := range s.Nodes {
		elements = append(elements, node)
	}
	return elements
}

func (s *ShoppingList) Merge(other *ShoppingList) {
	nodes := reunion([]map[string]Item{
		intersect(s.Nodes, other.Nodes),
		f(s.Nodes, other.Cc),
		f(other.Nodes, s.Cc),
	})
	s.Nodes = nodes
	s.Cc.Merge(other.Cc)
	
	for _, node := range s.Nodes {
		if otherNode, exists := other.Nodes[node.Name]; exists {
			node.Counter.Merge(otherNode.Counter)
		}
	}
}

func f(nodes map[string]Item, causality *CC) map[string]Item {
	nn := make(map[string]Item)

	for i, n := range nodes {
		if !causality.Contains(n.Dot) {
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

func (s *ShoppingList) String() string {
	var sb strings.Builder
	sb.WriteString("{    \033[91m")
	sb.WriteString(s.Id)
	sb.WriteString("\033[39m\n")
	for _, node := range s.Nodes {
		sb.WriteString("     (")
		sb.WriteString(node.Name)
		sb.WriteString(", ")
		sb.WriteString(fmt.Sprintf("%d", node.Counter.Value()))
		sb.WriteString("),\n")
	}
	sb.WriteString("\n     ")
	sb.WriteString(s.Cc.String())
	sb.WriteString("\n}")

	return sb.String()
}
