package server

import (
	"fmt"
)

type Test struct {
	n int
}

func NewTest(name string) *Test {
	fmt.Printf("\033[33m-- Testing %s\033[39m\n", name)
	return &Test{n: 0}
}

func (t *Test) check(condition bool) {
	t.n += 1

	if !condition {
		fmt.Printf("[\033[31m𐄂\033[39m] Test %d failed\n", t.n)
	} else {
		fmt.Printf("[\033[92m✓\033[39m] Test %d passed\n", t.n)
	}
}
