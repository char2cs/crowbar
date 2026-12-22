package reconcile

import "github.com/char2cs/crowbar/api/internal/app/flow/reconcile/internal/retrial"

var (
	ErrRetryNotFailed = retrial.ErrRetryNotFailed
	ErrRetryThread    = retrial.ErrRetryThread
	ErrRetryRemoval   = retrial.ErrRetryRemoval
	ErrRetryCancelled = retrial.ErrRetryCancelled
	ErrRetryRunning   = retrial.ErrRetryRunning
)
