package crdts

import "fmt"

// PNCounter = GCounter × GCounter
// ⊥ = (⊥, ⊥)
// inci ((p, n)) = (inci (p), n)
// deci ((p, n)) = (p, inci (n))
// value((p, n)) = value(p) − value(n)
// (p, n) U (p′, n′) = (p U p′, n U n′)

type GCounter struct {
	Counters map[string]int
}

func NewGCounter() *GCounter {
	return &GCounter{Counters: make(map[string]int)}
}

func (gc *GCounter) Inc(replica string, quantity int) {
	gc.Counters[replica] += quantity
}

func (gc *GCounter) Value() int {
	sum := 0
	for _, v := range gc.Counters {
		sum += v
	}
	return sum
}

func (gc *GCounter) Merge(other *GCounter) {
	for k, v := range other.Counters {
		if gc.Counters[k] < v {
			gc.Counters[k] = v
		}
	}
}

type PNCounter struct {
	Positive *GCounter
	Negative *GCounter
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
		Positive: pos,
		Negative: neg,
	}
}

func (pnc *PNCounter) Inc(replica string, quantity int) {
	pnc.Positive.Inc(replica, quantity)
}

func (pnc *PNCounter) Dec(replica string, quantity int) {
	pnc.Negative.Inc(replica, quantity)
}

func (pnc *PNCounter) Value() int {
	return pnc.Positive.Value() - pnc.Negative.Value()
}

func (pnc *PNCounter) Merge(other *PNCounter) {
	pnc.Positive.Merge(other.Positive)
	pnc.Negative.Merge(other.Negative)
}

func (gc *GCounter) String() string {
	return "{ " + fmt.Sprint(gc.Counters) + " }"
}

func (pnc *PNCounter) String() string {
	return "{\n     Positive: " + pnc.Positive.String() + "\n     Negative: " + pnc.Negative.String() + "\n}"
}
