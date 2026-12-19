package thread

import (
	"github.com/char2cs/crowbar/api/internal/domain/problem"
)

var (
	ErrDeleted          = problem.New(problem.NotFound, "thread: deleted")
	ErrNotPending       = problem.New(problem.Conflict, "thread: not pending")
	ErrNotFailed        = problem.New(problem.Conflict, "thread: not failed")
	ErrSubtreeWorking   = problem.New(problem.TreeSubtreeWorking, "A chat in here is still working; stop it first")
	ErrNoPendingMove    = problem.New(problem.NotFound, "thread: no such pending move")
	ErrMoveTargetFailed = problem.New(problem.FailedDependency, "thread: move target failed")
	ErrMoveTargetBusy   = problem.New(problem.Conflict, "thread: move target is still being prepared")
	ErrUnknownLevel     = problem.New(problem.InvalidArgument, "thread: provider declares no such permission level")
	ErrUnknownSurface   = problem.New(problem.InvalidArgument, "thread: unknown surface")
	ErrMintWithPrompt   = problem.New(problem.InvalidArgument, "thread: a ready thread carries no prompt")
)
