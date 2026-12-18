package schedule

import (
	"github.com/char2cs/crowbar/extensions/git/internal/schedule/internal/badge"
	"github.com/char2cs/crowbar/extensions/git/internal/schedule/internal/chat"
	"github.com/char2cs/crowbar/extensions/git/internal/schedule/internal/port"
	"github.com/char2cs/crowbar/extensions/git/internal/schedule/internal/pr"
	"github.com/char2cs/crowbar/extensions/git/internal/schedule/internal/remote"
	"github.com/char2cs/crowbar/extensions/git/internal/schedule/internal/row"
)

type (
	Chip           = pr.Chip
	Decoration     = badge.Decoration
	Decorations    = badge.Decorations
	Deps           = port.Deps
	DirtyTreeError = remote.DirtyTreeError
	Folder         = row.Folder
	Forge          = pr.Forge
	Kind           = row.Kind
	Logger         = port.Logger
	Marked         = badge.Marked
	Pull           = pr.Pull
	PullRequest    = pr.PullRequest
	Storage        = badge.Storage
	Target         = row.Target
	Thread         = chat.Thread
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
