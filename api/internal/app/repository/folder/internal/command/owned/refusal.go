package owned

import (
	"github.com/char2cs/crowbar/api/internal/domain/problem"
)

var (
	ErrFolderMissing        = problem.New(problem.NotFound, "no such folder")
	ErrNotOwner             = problem.New(problem.Forbidden, "only the owner of a folder changes it")
	ErrUserOwner            = problem.New(problem.Forbidden, "only an extension owns these folders")
	ErrPathOutside          = problem.New(problem.InvalidArgument, "the path lies outside the Space root and the allocated directories")
	ErrStale                = problem.New(problem.InvalidArgument, "stale")
	ErrBusyWithoutOperation = problem.New(problem.InvalidArgument, "a busy folder needs its open operation")
	ErrUnknownState         = problem.New(problem.InvalidArgument, "the folder state is not ready, busy or failed")
	ErrLeaseHeld            = problem.New(problem.OperationRunning, "another call holds this folder's lease")
	ErrRemovalRefused       = problem.New(problem.Forbidden, "only the user or the prepare action that made it removes this folder now")
)
