package folder

import (
	"github.com/char2cs/crowbar/api/internal/domain/thread"
)

type idle map[thread.ID]bool

func (i idle) IsWorking(
	thread thread.ID,
) bool {
	return i[thread]
}
