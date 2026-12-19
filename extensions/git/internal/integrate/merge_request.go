package integrate

import (
	"github.com/char2cs/crowbar/extensions/git/internal/lock"
)

type MergeRequest struct {
	Space          string
	Key            string
	Strategy       lock.Strategy
	IdempotencyKey string
}
