package crdts

import "fmt"

// PNCounter = GCounter × GCounter
// ⊥ = (⊥, ⊥)
// inci ((p, n)) = (inci (p), n)
// deci ((p, n)) = (p, inci (n))
// value((p, n)) = value(p) − value(n)
// (p, n) U (p′, n′) = (p U p′, n U n′)

type GCounter struct {
	counters map[string]int
}

func NewGCounter() *GCounter {
	return &GCounter{counters: make(map[string]int)}
}

func (gc *GCounter) Inc(replica string, quantity int) {
	gc.counters[replica] += quantity
}

func (gc *GCounter) Value() int {
	sum := 0
	for _, v := range gc.counters {
		sum += v
	}
	return sum
}

func (gc *GCounter) Merge(other *GCounter) {
	for k, v := range other.counters {
		if gc.counters[k] < v {
			gc.counters[k] = v
		}
	}
}

type PNCounter struct {
	positive *GCounter
	negative *GCounter
}

func NewPNCounter(quantity int) *PNCounter {
	pos := NewGCounter()
	neg := NewGCounter()

	if quantity > 0 {
		pos.Inc("init", quantity)
	} else if quantity < 0 {
		neg.Inc("init", quantity)
	}

	return &PNCounter{
		positive: pos,
		negative: neg,
	}
}

func (pnc *PNCounter) Inc(replica string, quantity int) {
	pnc.positive.Inc(replica, quantity)
}

func (pnc *PNCounter) Dec(replica string, quantity int) {
	pnc.negative.Inc(replica, quantity)
}

func (pnc *PNCounter) Value() int {
	return pnc.positive.Value() - pnc.negative.Value()
}

func (pnc *PNCounter) Merge(other *PNCounter) {
	pnc.positive.Merge(other.positive)
	pnc.negative.Merge(other.negative)
}

func (gc *GCounter) String() string {
	return "{ " + fmt.Sprint(gc.counters) + " }"
}

func (pnc *PNCounter) String() string {
	return "{\n     positive: " + pnc.positive.String() + "\n     negative: " + pnc.negative.String() + "\n}"
}
