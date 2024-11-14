package main

import (
	"fmt"

	"github.com/google/uuid"
)

// type CContext struct {
// 	Vector map[string]int
// }

// func NewCContext() *CContext {
// 	return &CContext{
// 		Vector: make(map[string]int),
// 	}
// }

// func (c *CContext) Next(ID string) int {
// 	c.Vector[ID] += 1
// 	return c.Vector[ID]
// }

type Dot struct {
	ID      string
	Version int
}

type CasualContext struct {
	ID   string
	Dots []Dot
}

func NewCasualContext() *CasualContext {
	return &CasualContext{
		ID:   uuid.New().String(),
		Dots: []Dot{},
	}
}

func (c *CasualContext) Next() Dot {
	new := Dot{c.ID, c.Max().Version + 1}
	c.Dots = append(c.Dots, new)
	return new
}

func (c *CasualContext) Max() Dot {
	max := 0
	for _, v := range c.Dots {
		if v.ID == c.ID && v.Version > max {
			max = v.Version
		}
	}
	return Dot{c.ID, max}
}

func (c *CasualContext) Merge(other *CasualContext) {
	// TODO
}

// Print the CasualContext
func (c *CasualContext) Print() {
	fmt.Println("{")
	for _, v := range c.Dots {
		fmt.Println("	(", v.ID, ", ", v.Version, "),")
	}
	fmt.Println("}")
}

//
//
//
//
//
//
//
//
//
//
//
//
//
//
//
//
//
//
//
//
//
//
//
//
//
//
//

type Item struct {
	name     string
	quantity int
	dot      Dot
}

type CAWSet struct {
	ID       string
	elements []Item
	context  []Dot
}

// func NewCAWSet(ID string) *CAWSet {
// 	return &CAWSet{
// 		ID:       ID,
// 		elements: [],
// 		context:  [],
// 	}
// }

func (s *CAWSet) Add(Item Item) {

}

func (s *CAWSet) Remove() {}

func (s *CAWSet) Merge(other *CAWSet) {}

func (s *CAWSet) Elements() []Item {
	return nil
}
