package schedule

import (
	"github.com/char2cs/crowbar/extensions/git/internal/schedule/internal/pr"
	"github.com/char2cs/crowbar/extensions/git/internal/schedule/internal/row"
)

type (
	Chip = pr.Chip
)

const (
	KindRepo     = row.KindRepo
	KindWorktree = row.KindWorktree
	PullClosed   = pr.PullClosed
	PullMerged   = pr.PullMerged
	PullOpen     = pr.PullOpen
	TargetFolder = row.TargetFolder
	TargetThread = row.TargetThread
)
