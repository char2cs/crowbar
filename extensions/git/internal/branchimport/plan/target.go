package plan

import (
	"github.com/char2cs/crowbar/extensions/git/internal/folder/owner"
	"github.com/char2cs/crowbar/extensions/git/internal/guest/invocation"
)

type Target struct {
	Call          invocation.Call
	Repo          string
	Branch        string
	Path          string
	Key           string
	DefaultBranch string
	Roster        Roster
}

func (t Target) Attempt(
	branch string,
	path string,
	parent string,
	thread *string,
) Attempt {
	key := owner.WorktreeKey(t.Repo, path)
	return Attempt{
		Space:     t.Call.SpaceID,
		SpaceRoot: t.Call.SpaceRoot,
		Repo:      t.Repo,
		Branch:    branch,
		Path:      path,
		Key:       key,
		parent:    parent,
		Thread:    thread,
		Rev:       t.Roster.ByKey[key].Rev,
	}
}
