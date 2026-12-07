package migration

import (
	"database/sql"
)

type chatledgerCells struct {
	vals []sql.NullString
	next int
	err  error
}

const (
	providerCellCount     = 3
	runnerCellCount       = 4
	conversationCellCount = 5
	interruptionCellCount = 9
	turnCellCount         = 16
	toolCellCount         = 17
	choiceCellCount       = 19
	subagentCellCount     = 8
	storeDirMode          = 0o700
)
