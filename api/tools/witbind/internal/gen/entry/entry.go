package entry

import (
	"github.com/char2cs/crowbar/api/tools/witbind/internal/wit/model"
)

type Entry struct {
	Type  *model.Type
	Key   string
	Go    string
	Lift  bool
	Lower bool
}

func (e *Entry) Has(dir Direction) bool {
	if dir == Lift {
		return e.Lift
	}
	return e.Lower
}

func (e *Entry) Mark(dir Direction) {
	if dir == Lift {
		e.Lift = true
		return
	}
	e.Lower = true
}
