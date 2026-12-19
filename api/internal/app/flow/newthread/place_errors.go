package newthread

import (
	"github.com/char2cs/crowbar/api/internal/domain/problem"
)

var (
	ErrNotPlaced      = problem.New(problem.Conflict, "newthread: the owner neither placed the thread nor returned a folder")
	ErrUnknownFolder  = problem.New(problem.Conflict, "newthread: the owner returned a folder it does not own")
	ErrFolderNotReady = problem.New(problem.Conflict, "newthread: the returned folder is not ready")
)
