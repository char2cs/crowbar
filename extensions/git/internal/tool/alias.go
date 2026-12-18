package tool

import (
	"github.com/char2cs/crowbar/extensions/git/internal/tool/internal/filescope"
	"github.com/char2cs/crowbar/extensions/git/internal/tool/internal/invoke"
	"github.com/char2cs/crowbar/extensions/git/internal/tool/internal/port"
	"github.com/char2cs/crowbar/extensions/git/internal/tool/internal/thread"
)

type (
	BranchOuter   = port.BranchOuter
	BranchRenamer = port.BranchRenamer
	Comment       = thread.Comment
	Deps          = port.Deps
	FileOutline   = filescope.FileOutline
	Hunk          = filescope.Hunk
	Message       = thread.Message
	Pending       = port.Pending
	Posting       = thread.Posting
	Scope         = filescope.Scope
	ScopeFile     = filescope.ScopeFile
	Side          = thread.Side
	Thread        = thread.Thread
)

const (
	NameBranchOut    = invoke.NameBranchOut
	NameList         = invoke.NameList
	NamePost         = invoke.NamePost
	NameReply        = invoke.NameReply
	NameResolve      = invoke.NameResolve
	NameScope        = invoke.NameScope
	NameSetBranch    = invoke.NameSetBranch
	NameWaitComments = invoke.NameWaitComments
	SideLeft         = thread.SideLeft
	SideRight        = thread.SideRight
)
