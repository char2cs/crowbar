package flow

import (
	"github.com/char2cs/crowbar/extensions/git/internal/app/port"
	appsession "github.com/char2cs/crowbar/extensions/git/internal/app/session"
	"github.com/char2cs/crowbar/extensions/git/internal/app/space"
	"github.com/char2cs/crowbar/extensions/git/internal/change"
	"github.com/char2cs/crowbar/extensions/git/internal/forge/identity"
	"github.com/char2cs/crowbar/extensions/git/internal/tool"
	wirefolder "github.com/char2cs/crowbar/extensions/git/internal/wire/folder"
	wiretool "github.com/char2cs/crowbar/extensions/git/internal/wire/tool"
)

type QueryFlows struct {
	Refs       space.BaseRefs
	Change     *change.Service
	Tool       *tool.Service
	Identities *identity.Identities
}

func NewQueryFlows(
	p port.Ports,
	c Core,
	s State,
	calls *appsession.Session,
	w WorktreeFlows,
	r RecordFlows,
) QueryFlows {
	folders := space.ChangeFolders{Folders: p.FolderReader, Worktrees: c.Worktrees, Locks: wirefolder.NewLocks(s.Lock)}
	refs := space.BaseRefs{Calls: calls, Folders: folders, Status: c.Status}
	return QueryFlows{
		Refs: refs,
		Change: change.New(change.Deps{
			Folders:    folders,
			Status:     c.Status,
			Diff:       c.Diff,
			Threads:    r.Review,
			Strategies: s.Lock,
			Pulls:      c.forge.Pulls(),
			Logger:     p.Logger,
		}),
		Tool: tool.New(wiretool.NewDeps(wiretool.Ports{
			Reviews:  r.Review,
			Comments: r.Review,
			Diff:     c.Diff,
			Refs:     refs,
			Pending:  p.Waits,
			Branch:   w.Branchout,
		})),
		Identities: c.forge.Identities(),
	}
}
