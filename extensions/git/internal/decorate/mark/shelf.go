package mark

import (
	"slices"
)

type shelf struct {
	room  int
	marks []Mark
	held  map[string]bool
}

func newShelf(room int) *shelf {
	return &shelf{room: room, held: map[string]bool{}}
}

func (s *shelf) put(own Mark) {
	conflicted, found := s.held[own.Path]
	if !found {
		s.insert(own)
		return
	}
	at, _ := slices.BinarySearchFunc(s.marks, Mark{Path: own.Path, Conflicted: conflicted}, Mark.order)
	if own.yieldsTo(s.marks[at]) {
		return
	}
	s.marks = slices.Delete(s.marks, at, at+1)
	s.insert(own)
}

func (s *shelf) insert(own Mark) {
	at, _ := slices.BinarySearchFunc(s.marks, own, Mark.order)
	if at == s.room {
		return
	}
	if len(s.marks) == s.room {
		delete(s.held, s.marks[s.room-1].Path)
		s.marks = s.marks[:s.room-1]
	}
	s.marks = slices.Insert(s.marks, at, own)
	s.held[own.Path] = own.Conflicted
}
