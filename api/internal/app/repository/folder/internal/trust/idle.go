package trust

import (
	domainthread "github.com/char2cs/crowbar/api/internal/domain/thread"
)

type Idle map[domainthread.ID]bool

func (i Idle) IsWorking(
	thread domainthread.ID,
) bool {
	return i[thread]
}
