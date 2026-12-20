package forge

import (
	"github.com/char2cs/crowbar/extensions/git/internal/branchimport/repo"
	"github.com/char2cs/crowbar/extensions/git/internal/forge"
	"github.com/char2cs/crowbar/extensions/git/internal/forge/avatar"
	"github.com/char2cs/crowbar/extensions/git/internal/forge/check"
	"github.com/char2cs/crowbar/extensions/git/internal/forge/identity"
	port "github.com/char2cs/crowbar/extensions/git/internal/repoimport/port"
	reviewport "github.com/char2cs/crowbar/extensions/git/internal/review/port"
	pr "github.com/char2cs/crowbar/extensions/git/internal/schedule/pr"
	wiregit "github.com/char2cs/crowbar/extensions/git/internal/wire/git"
)

type Instance struct {
	forge      *forge.Forge
	avatars    *avatar.Source
	identities *identity.Identities
}

func New(deps Deps) *Instance {
	avatars := avatar.NewAvatars(deps.Fetcher)
	exec := runnerExec{runner: deps.Exec}
	return &Instance{
		forge:      forge.New(forge.Deps{Exec: exec, Clock: deps.Clock, Debug: deps.Debug}),
		avatars:    avatars,
		identities: identity.NewIdentities(exec, avatars),
	}
}

func NewChecker(
	exec wiregit.Runner,
	sink check.StatusSink,
) *check.Check {
	return check.NewChecker(runnerExec{runner: exec}, sink)
}

func (i *Instance) BranchImport() repo.Forge {
	return i.forge
}

func (i *Instance) RepoImport() port.Forge {
	return i.forge
}

func (i *Instance) Schedule() pr.Forge {
	return scheduleView{forge: i.forge}
}

func (i *Instance) ReviewAvatars() reviewport.Avatars {
	return i.avatars
}

func (i *Instance) RepoAvatars() port.Avatars {
	return repoAvatars{forge: i.forge, avatars: i.avatars}
}

func (i *Instance) Pulls() *forge.Forge {
	return i.forge
}

func (i *Instance) Identities() *identity.Identities {
	return i.identities
}
