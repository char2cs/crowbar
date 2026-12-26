package rule

import (
	"github.com/char2cs/crowbar/api/internal/domain/thread"
)

type Quiet func(id thread.ID) bool

func (q Quiet) IsWorking(
	id thread.ID,
) bool {
	return q(id)
}

func Never(
	_ thread.ID,
) bool {
	return false
}
