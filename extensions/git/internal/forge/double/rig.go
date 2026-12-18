package double

import (
	"time"

	"github.com/char2cs/crowbar/extensions/git/internal/forge"
)

type Rig struct {
	Exec  *Exec
	Clock *Clock
	Debug *Debug
	Forge *forge.Forge
}

func NewRig() *Rig {
	exec := NewExec()
	clock := NewClock(time.Date(2026, time.January, 1, 0, 0, 0, 0, time.UTC))
	debug := &Debug{}
	return &Rig{
		Exec:  exec,
		Clock: clock,
		Debug: debug,
		Forge: forge.New(forge.Deps{Exec: exec, Clock: clock, Debug: debug}),
	}
}

func (r *Rig) GithubSignedIn() {
	r.Exec.Ok(RemoteCall, GithubURL+"\n")
	r.Exec.Ok(GhAuthCall, "")
	r.Exec.Ok(GhBranches, "")
}

func (r *Rig) GitlabSignedIn() {
	r.Exec.Ok(RemoteCall, GitlabURL+"\n")
	r.Exec.Ok(GlabAuth, "")
	r.Exec.Ok(GlabBranch, "")
}
