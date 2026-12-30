package forge

import (
	"github.com/char2cs/crowbar/extensions/git/internal/branchimport/repo"
	"github.com/char2cs/crowbar/extensions/git/internal/forge"
	"github.com/char2cs/crowbar/extensions/git/internal/forge/avatar"
	"github.com/char2cs/crowbar/extensions/git/internal/forge/identity"
	"github.com/char2cs/crowbar/extensions/git/internal/forge/run"
	"github.com/char2cs/crowbar/extensions/git/internal/forge/toolcheck"
	port "github.com/char2cs/crowbar/extensions/git/internal/repoimport/port"
	reviewport "github.com/char2cs/crowbar/extensions/git/internal/review/port"
	pr "github.com/char2cs/crowbar/extensions/git/internal/schedule/pr"
)

type Instance struct {
	forge      forge.Forge
	avatars    avatar.Source
	identities identity.Identities
	exec       run.Exec
}

func New(deps Deps) *Instance {
	avatars := avatar.NewSource(deps.Fetcher)
	exec := runnerExec{runner: deps.Exec}
	return &Instance{
		forge:      forge.New(forge.Deps{Exec: exec, Clock: deps.Clock, Debug: deps.Debug}),
		avatars:    avatars,
		identities: identity.NewIdentities(exec, avatars),
		exec:       exec,
	}
}

func (i *Instance) Exec() run.Exec {
	return i.exec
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

func (i *Instance) Pulls() forge.Forge {
	return i.forge
}

func (i *Instance) ToolCheck(sink toolcheck.FactSink) toolcheck.Checker {
	return toolcheck.NewChecker(i.exec, sink)
}

func (i *Instance) Identities() identity.Identities {
	return i.identities
}
