package crdts

import (
	"fmt"
	"strings"
)

type Dot struct {
	ID      string
	Version int
}

type CC struct { // CasualContext
	ID   string
	Dots []Dot
}

func NewCasualContext(ID string) *CC {
	return &CC{
		ID:   ID,
		Dots: []Dot{},
	}
}

func (cc *CC) Next() Dot {
	new := Dot{cc.ID, cc.Max().Version + 1}
	cc.Dots = append(cc.Dots, new)
	return new
}

func (cc *CC) Max() Dot {
	max := 0
	for _, v := range cc.Dots {
		if v.ID == cc.ID && v.Version > max {
			max = v.Version
		}
	}
	return Dot{cc.ID, max}
}

func (cc *CC) Contains(dot Dot) bool {
	for _, v := range cc.Dots {
		if v.ID == dot.ID && v.Version == dot.Version {
			return true
		}
	}
	return false
}

func (cc *CC) Merge(other *CC) {
	for _, v := range other.Dots {
		if !cc.Contains(v) {
			cc.Dots = append(cc.Dots, v)
		}
	}
}

func (cc *CC) String() string {
	var sb strings.Builder
	sb.WriteString("{ ")
	for _, v := range cc.Dots {
		sb.WriteString("	(")
		sb.WriteString(v.ID)
		sb.WriteString(", ")
		sb.WriteString(fmt.Sprintf("%d", v.Version))
		sb.WriteString("), ")
	}
	sb.WriteString(" }")

	return sb.String()
}
