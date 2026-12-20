package tool

import (
	"github.com/char2cs/crowbar/extensions/git/internal/tool/internal/invoke"
	"github.com/char2cs/crowbar/extensions/git/internal/tool/internal/port"
	"github.com/char2cs/crowbar/extensions/git/internal/tool/internal/thread"
)

type (
	BranchOuter = port.BranchOuter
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
