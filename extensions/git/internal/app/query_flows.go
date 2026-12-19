package app

import (
	"github.com/char2cs/crowbar/extensions/git/internal/change"
	"github.com/char2cs/crowbar/extensions/git/internal/forge"
	"github.com/char2cs/crowbar/extensions/git/internal/tool"
	wirefolder "github.com/char2cs/crowbar/extensions/git/internal/wire/folder"
	wiretool "github.com/char2cs/crowbar/extensions/git/internal/wire/tool"
)

type queryFlows struct {
	refs       baseRefs
	change     *change.Service
	tool       *tool.Service
	identities *forge.Identities
}

func newQueryFlows(
	p ports,
	c core,
	s state,
	calls *session,
	w worktreeFlows,
	r recordFlows,
) queryFlows {
	folders := changeFolders{folders: p.folderReader, worktrees: c.worktrees, locks: wirefolder.NewLocks(s.lock)}
	refs := baseRefs{calls: calls, folders: folders, status: c.status}
	return queryFlows{
		refs: refs,
		change: change.New(change.Deps{
			Folders:    folders,
			Status:     c.status,
			Diff:       c.diff,
			Threads:    r.review,
			Strategies: s.lock,
			Pulls:      c.forge.Pulls(),
			Logger:     p.logger,
		}),
		tool: tool.New(wiretool.NewDeps(wiretool.Ports{
			Reviews:  r.review,
			Comments: r.review,
			Diff:     c.diff,
			Refs:     refs,
			Pending:  p.waits,
			Branch:   w.branchout,
		})),
		identities: c.forge.Identities(),
	}
}
