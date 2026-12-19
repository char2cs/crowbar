package trust

import "github.com/char2cs/crowbar/api/internal/domain"

type Idle map[domain.ThreadID]bool

func (i Idle) IsWorking(
	thread domain.ThreadID,
) bool {
	return i[thread]
}
