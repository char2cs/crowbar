package transcript

import (
	"github.com/char2cs/crowbar/api/internal/domain/ledger"
	"github.com/char2cs/crowbar/api/internal/domain/problem"
)

var (
	ErrProblemNotFound        = problem.ErrNotFound
	ErrProblemInvalidArgument = problem.ErrInvalidArgument
	ErrLedgerUnreadableRow    = ledger.ErrUnreadableRow
	ErrSnapshotThreadNotFound = problem.New(problem.NotFound, "snapshot: thread not found")
	ErrSnapshotBlobNotFound   = problem.New(problem.NotFound, "snapshot: blob not found")
	ErrSnapshotThreadDeleted  = problem.New(problem.NotFound, "snapshot: thread deleted")
)
