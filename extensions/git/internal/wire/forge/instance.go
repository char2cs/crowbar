package forge

import (
	"github.com/char2cs/crowbar/extensions/git/internal/branchimport"
	"github.com/char2cs/crowbar/extensions/git/internal/forge"
	"github.com/char2cs/crowbar/extensions/git/internal/repoimport"
	"github.com/char2cs/crowbar/extensions/git/internal/review"
	"github.com/char2cs/crowbar/extensions/git/internal/schedule"
	wiregit "github.com/char2cs/crowbar/extensions/git/internal/wire/git"
)

type Instance struct {
	forge   *forge.Forge
	avatars *forge.Avatars
}

func New(deps Deps) *Instance {
	return &Instance{
		forge:   forge.New(forge.Deps{Exec: runnerExec{runner: deps.Exec}, Clock: deps.Clock, Debug: deps.Debug}),
		avatars: forge.NewAvatars(deps.Fetcher),
	}
}

func NewChecker(
	exec wiregit.Runner,
	sink forge.StatusSink,
) *forge.Checker {
	return forge.NewChecker(runnerExec{runner: exec}, sink)
}

func (i *Instance) BranchImport() branchimport.Forge {
	return i.forge
}

func (i *Instance) RepoImport() repoimport.Forge {
	return i.forge
}

func (i *Instance) Schedule() schedule.Forge {
	return scheduleView{forge: i.forge}
}

func (i *Instance) ReviewAvatars() review.Avatars {
	return i.avatars
}

func (i *Instance) RepoAvatars() repoimport.Avatars {
	return repoAvatars{forge: i.forge, avatars: i.avatars}
}
