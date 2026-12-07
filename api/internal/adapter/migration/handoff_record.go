package migration

import "github.com/char2cs/crowbar/api/internal/core/migrate"

const (
	handoffLocks      = "lock-overrides"
	handoffStrategies = "merge-strategies"
	handoffViewed     = "viewed-marks"
	handoffMoves      = "pending-moves"
)

const (
	handoffLockPrefix   = "locks/"
	handoffReviewPrefix = "review/"
	handoffMovePrefix   = "move/"
)

type handoffRecord struct {
	Key    string
	Value  any
	Counts migrate.Counts
}
