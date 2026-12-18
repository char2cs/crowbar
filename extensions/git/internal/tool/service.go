package tool

import (
	"github.com/char2cs/crowbar/extensions/git/internal/guest/route"
)

const (
	NameBranchOut    = "branch_out"
	NameSetBranch    = "set_branch_name"
	NamePost         = "post_review_comment"
	NameReply        = "reply_to_review_thread"
	NameResolve      = "resolve_review_thread"
	NameList         = "list_review_threads"
	NameScope        = "get_review_scope"
	NameWaitComments = "wait_for_review_comments"
	ActionScope      = "git.review-scope"
)

type Service struct {
	deps Deps
}

func New(deps Deps) *Service {
	return &Service{deps: deps}
}

func (s *Service) Tools() map[string]route.ToolFunc {
	return map[string]route.ToolFunc{
		NameBranchOut:    s.deps.BranchOut.BranchOut,
		NameSetBranch:    s.deps.Rename.SetBranchName,
		NamePost:         s.postComment,
		NameReply:        s.replyToThread,
		NameResolve:      s.resolveThread,
		NameList:         s.listThreads,
		NameScope:        s.getScope,
		NameWaitComments: s.waitForComments,
	}
}
