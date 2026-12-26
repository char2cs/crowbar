package forge

import (
	"github.com/char2cs/crowbar/extensions/git/internal/forge/kind"
	"github.com/char2cs/crowbar/extensions/git/internal/forge/port"
	"github.com/char2cs/crowbar/extensions/git/internal/forge/provider"
	forgepull "github.com/char2cs/crowbar/extensions/git/internal/forge/pull"
	"github.com/char2cs/crowbar/extensions/git/internal/forge/run"
)

type client struct {
	repo  port.RepoReader
	pulls forgepull.Reader
}

func newClient(
	cli run.Caller,
	found kind.Detection,
) (
	c client,
	ok bool,
) {
	switch found.Kind {
	case kind.GitHub:
		reader := provider.NewGitHub(cli, found.Remote)
		return client{repo: reader, pulls: reader}, true
	case kind.GitLab:
		reader := provider.NewGitLab(cli)
		return client{repo: reader, pulls: reader}, true
	case kind.None:
	}
	return client{}, false
}
