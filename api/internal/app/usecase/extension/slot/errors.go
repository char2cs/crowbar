package slot

import (
	"github.com/char2cs/crowbar/api/internal/domain/problem"
)

var (
	ErrUnknownSlot    = problem.New(problem.NotFound, "slot not found")
	ErrSlotSpace      = problem.New(problem.InvalidArgument, "slot space is required")
	ErrSlotFolderGone = problem.New(problem.InvalidArgument, "slot folder does not exist")
)
