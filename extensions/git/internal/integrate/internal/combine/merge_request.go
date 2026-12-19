package combine

import (
	"github.com/char2cs/crowbar/extensions/git/internal/lock/scope"
)

type MergeRequest struct {
	Space          string
	Key            string
	Strategy       scope.Strategy
	IdempotencyKey string
}
