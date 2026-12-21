package table

import (
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/thread/table/internal/exit"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/thread/table/internal/roster"
)

type Table[X any] struct {
	roster.Finder
	roster.Census
	roster.Admission
	exit.Starts
	exit.Marks
	exit.Claims[X]
	exit.Launches
	exit.Dormancy
}

func NewTable[X any]() Table[X] {
	tracked := &tabling[X]{byThread: map[string]*entry[X]{}, byRunner: map[string]*entry[X]{}}
	return Table[X]{
		Finder:    tracked,
		Census:    tracked,
		Admission: tracked,
		Starts:    tracked,
		Marks:     tracked,
		Claims:    tracked,
		Launches:  tracked,
		Dormancy:  tracked,
	}
}
