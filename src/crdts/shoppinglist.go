package crdts

import "sync"

type Element struct {
	Value   string
	Version string
}

type ORSet struct {
	e     map[string]Element
	t     map[string]bool
	mutex sync.Mutex
}

func NewORSet() *ORSet {
	return &ORSet{
		e: make(map[string]Element),
		t: make(map[string]bool),
	}
}

func (s *ORSet) Add(value, version string) {
	s.mutex.Lock()
	defer s.mutex.Unlock()

	if !s.t[version] {
		s.e[version] = Element{Value: value, Version: version}
	}
}

func (s *ORSet) Remove(version string) {
	s.mutex.Lock()
	defer s.mutex.Unlock()

	delete(s.e, version)
	s.t[version] = true
}

func (s *ORSet) Merge(other *ORSet) {
	s.mutex.Lock()
	defer s.mutex.Unlock()

	for version, elem := range other.e {
		if !s.t[version] {
			s.e[version] = elem
		}
	}

	for version := range other.t {
		s.t[version] = true
		delete(s.e, version)
	}
}

func (s *ORSet) ListElements() []Element {
	s.mutex.Lock()
	defer s.mutex.Unlock()

	result := make([]Element, 0, len(s.e))
	for _, elem := range s.e {
		result = append(result, elem)
	}
	return result
}
