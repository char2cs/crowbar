package probe

import (
	"time"

	domainoperation "github.com/char2cs/crowbar/api/internal/domain/operation"
	domainthread "github.com/char2cs/crowbar/api/internal/domain/thread"
)

const (
	Kind     = domainoperation.Kind("git.worktree-add")
	FirstID  = "0b8f3a52-1f0e-4a8e-9a53-3a52f4c4d101"
	SecondID = "0b8f3a52-1f0e-4a8e-9a53-3a52f4c4d102"
	Space    = "space-1"
)

const ThreadID = domainthread.ID("thread-1")

func LeaseEpoch() time.Time {
	return time.Date(2026, 12, 7, 12, 0, 0, 0, time.UTC)
}
