package record

import (
	"github.com/char2cs/crowbar/api/internal/domain/problem"
)

var (
	ErrNotFound         = problem.New(problem.NotFound, "That chat is no longer there.")
	ErrDeleted          = problem.New(problem.NotFound, "That chat has been deleted.")
	ErrNotPending       = problem.New(problem.Conflict, "thread: not pending")
	ErrStarted          = problem.New(problem.Conflict, "thread: already started")
	ErrNotFailed        = problem.New(problem.Conflict, "thread: not failed")
	ErrFailed           = problem.New(problem.Conflict, "thread: failed")
	ErrSubtreeWorking   = problem.New(problem.TreeSubtreeWorking, "A chat in here is still working; stop it first")
	ErrNoPendingMove    = problem.New(problem.NotFound, "There is no move waiting for this chat.")
	ErrMoveBroken       = problem.New(problem.FailedDependency, "Crowbar could not finish the move; the chat stays where it was")
	ErrMoveTargetFailed = problem.New(problem.FailedDependency, "The destination could not be set up, so the chat stays where it was.")
	ErrMoveTargetGone   = problem.New(problem.NotFound, "The folder this chat was moving to is gone")
	ErrMoveTargetBusy   = problem.New(problem.Conflict, "The destination is still being set up. Try again in a moment.")
	ErrUnknownLevel     = problem.New(problem.InvalidArgument, "thread: provider declares no such permission level")
	ErrUnknownSurface   = problem.New(problem.InvalidArgument, "thread: unknown surface")
	ErrMintWithPrompt   = problem.New(problem.InvalidArgument, "thread: a ready thread carries no prompt")
	ErrStopped          = problem.New(problem.Conflict, "This chat was stopped before your message was sent.")
	ErrNoLiveRunner     = problem.New(problem.NotFound, "The agent for this chat is no longer running.")
	ErrHasLiveRunner    = problem.New(problem.Conflict, "thread: already has a live runner")
	ErrBusy             = problem.New(problem.ChatBusy, "thread: a turn or a subagent is in progress")
)
