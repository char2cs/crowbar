package collect

import (
	"github.com/char2cs/crowbar/api/tools/witbind/internal/wit/model"
)

type Requirements struct {
	queue []Requirement
}

func (r *Requirements) add(
	t *model.Type,
	dir Direction,
) {
	r.queue = append(r.queue, Requirement{Type: t, Dir: dir})
}

func (r *Requirements) Next() (
	requirement Requirement,
	found bool,
) {
	if len(r.queue) == 0 {
		return requirement, false
	}
	requirement = r.queue[0]
	r.queue = r.queue[1:]
	return requirement, true
}
