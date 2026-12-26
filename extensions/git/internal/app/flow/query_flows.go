package flow

import (
	"github.com/char2cs/crowbar/extensions/git/internal/app/port"
	appsession "github.com/char2cs/crowbar/extensions/git/internal/app/session"
	"github.com/char2cs/crowbar/extensions/git/internal/app/space/ancestry"
	"github.com/char2cs/crowbar/extensions/git/internal/change"
	"github.com/char2cs/crowbar/extensions/git/internal/forge/identity"
	"github.com/char2cs/crowbar/extensions/git/internal/tool"
	"github.com/char2cs/crowbar/extensions/git/internal/wire/refusal"
	wiretool "github.com/char2cs/crowbar/extensions/git/internal/wire/tool"
)

type QueryFlows struct {
	Refs       ancestry.BaseRefs
	Change     change.Service
	Tool       tool.Tool
	Identities identity.Identities
}

func NewQueryFlows(
	p port.Set,
	c Core,
	s State,
	calls appsession.Session,
	w WorktreeFlows,
	r RecordFlows,
) QueryFlows {
	folders := ancestry.NewChangeFolders(p.FolderReader, c.Worktrees, refusal.NewLocks(s.Lock))
	refs := ancestry.NewBaseRefs(calls, folders, c.Status)
	return QueryFlows{
		Refs: refs,
		Change: change.New(change.Deps{
			Folders:    folders,
			Status:     c.Status,
			Diff:       c.Diff,
			Threads:    r.Review,
			Titles:     p.ThreadReader,
			Strategies: s.Lock,
			Pulls:      c.forge.Pulls(),
			Logger:     p.Logger,
		}),
		Tool: tool.New(wiretool.NewDeps(wiretool.Ports{
			Reviews:  r.Listing,
			History:  r.History,
			Comments: r.Review,
			Diff:     c.Diff,
			Refs:     refs,
			Pending:  p.Waits,
			Branch:   w.Branchout,
			Folders:  p.FolderReader,
		})),
		Identities: c.forge.Identities(),
	}
}
