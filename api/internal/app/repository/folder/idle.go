package folder

import "github.com/char2cs/crowbar/api/internal/domain"

type idle map[domain.ThreadID]bool

func (i idle) IsWorking(
	thread domain.ThreadID,
) bool {
	return i[thread]
}
