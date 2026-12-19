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
	pulls forgepull.PullReader
}

func newClient(
	cli *run.CliRunner,
	found kind.Detection,
) (
	c client,
	ok bool,
) {
	switch found.Kind {
	case kind.KindGitHub:
		reader := provider.NewGitHub(cli, found.Remote)
		return client{repo: reader, pulls: reader}, true
	case kind.KindGitLab:
		reader := provider.NewGitLab(cli)
		return client{repo: reader, pulls: reader}, true
	default:
		return client{}, false
	}
}
