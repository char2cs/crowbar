package hosting

import (
	"fmt"

	"github.com/char2cs/crowbar/extensions/git/internal/forge/fault"
	"github.com/char2cs/crowbar/extensions/git/internal/forge/kind"
	"github.com/char2cs/crowbar/extensions/git/internal/forge/locate"
	"github.com/char2cs/crowbar/extensions/git/internal/forge/run"
	"github.com/char2cs/crowbar/extensions/git/internal/hosting/github"
	"github.com/char2cs/crowbar/extensions/git/internal/hosting/gitlab"
	"github.com/char2cs/crowbar/extensions/git/internal/hosting/internal/rest"
	"github.com/char2cs/crowbar/extensions/git/internal/hosting/port"
	"github.com/char2cs/crowbar/extensions/guest/problem"
)

const notOnAForge = "%s has no GitHub or GitLab remote"

func Open(
	exec run.Exec,
	repository locate.Repository,
) (
	forge port.Forge,
	err error,
) {
	client := rest.Client{Exec: exec, Cwd: repository.Root, Host: repository.Host}
	switch repository.Kind {
	case kind.GitHub:
		client.Site = fault.GitHub()
		return github.New(client, repository.Slug), nil
	case kind.GitLab:
		client.Site = fault.GitLab()
		return gitlab.New(client, repository.Slug), nil
	case kind.None:
	}
	return nil, problem.Invalid(fmt.Sprintf(notOnAForge, repository.Slug))
}
