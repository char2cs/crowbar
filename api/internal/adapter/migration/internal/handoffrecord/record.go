package handoffrecord

import (
	migratetally "github.com/char2cs/crowbar/api/internal/core/migrate/tally"
)

const (
	Locks      = "lock-overrides"
	Strategies = "merge-strategies"
	Viewed     = "viewed-marks"
	Moves      = "pending-moves"
)

const (
	LockPrefix   = "locks/"
	ReviewPrefix = "review/"
	MovePrefix   = "move/"
)

type Record struct {
	Key    string
	Value  any
	Counts migratetally.Counts
}
