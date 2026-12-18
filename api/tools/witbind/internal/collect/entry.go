package collect

import (
	"github.com/char2cs/crowbar/api/tools/witbind/internal/model"
)

type Entry struct {
	Type    *model.Type
	Key     string
	Go      string
	Lift    bool
	Lower   bool
	Foreign bool
}

func (e *Entry) has(dir Direction) bool {
	if dir == Lift {
		return e.Lift
	}
	return e.Lower
}

func (e *Entry) mark(dir Direction) {
	if dir == Lift {
		e.Lift = true
		return
	}
	e.Lower = true
}
