package double

import (
	"time"

	"github.com/char2cs/crowbar/extensions/git/internal/forge"
)

const (
	Repo        = "/repo"
	GithubURL   = "https://github.com/acme/app.git"
	GitlabURL   = "git@gitlab.com:acme/app.git"
	RemoteCall  = "git remote get-url origin"
	GhAuthCall  = "gh auth status"
	GlabAuth    = "glab auth status"
	GhBranches  = "gh api repos/acme/app/branches --paginate --jq .[] | select(.protected) | .name"
	GlabBranch  = "glab api projects/:id/protected_branches --jq .[].name"
	GhPRList    = "gh pr list --head feature --json number,state,url,title,baseRefName,headRefOid --state all"
	GlabPRList  = "glab mr list --source-branch feature --state all --output json"
	GhOpenList  = "gh pr list --state open --limit 500 --json number,state,url,title,headRefName,baseRefName"
	GlabOpen    = "glab mr list --state opened --output json"
	GhOwnerCall = "gh api repos/acme/app --jq .owner.avatar_url"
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
