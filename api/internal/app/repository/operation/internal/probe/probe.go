package probe

import (
	"time"

	"github.com/char2cs/crowbar/api/internal/domain"
	domainoperation "github.com/char2cs/crowbar/api/internal/domain/operation"
)

const (
	Kind     = domainoperation.Kind("git.worktree-add")
	FirstID  = "0b8f3a52-1f0e-4a8e-9a53-3a52f4c4d101"
	SecondID = "0b8f3a52-1f0e-4a8e-9a53-3a52f4c4d102"
	Space    = "space-1"
)

const ThreadID = domain.ThreadID("thread-1")

func LeaseEpoch() time.Time {
	return time.Date(2026, 12, 7, 12, 0, 0, 0, time.UTC)
}
