package identity

import (
	"strings"

	"github.com/char2cs/crowbar/extensions/git/internal/forge/avatar"
	"github.com/char2cs/crowbar/extensions/git/internal/forge/provider"
	"github.com/char2cs/crowbar/extensions/git/internal/forge/run"
)

type localIdentities struct {
	cli     run.Caller
	avatars avatar.Source
}

func NewIdentities(
	exec run.Exec,
	avatars avatar.Source,
) Identities {
	return &localIdentities{cli: run.NewCLIRunner(exec), avatars: avatars}
}

func (i *localIdentities) Current(cwd string) Identity {
	if identity, ok := i.fromGH(cwd); ok {
		identity.AvatarURL = i.avatarOf(identity)
		return identity
	}
	return i.fromGitConfig(cwd)
}

func (i *localIdentities) fromGH(cwd string) (
	identity Identity,
	ok bool,
) {
	out, err := i.cli.Run(run.NewCall(run.ToolGH, cwd, "api", "user"))
	if err != nil {
		return Identity{}, false
	}
	user, err := provider.Decode[githubUser](out)
	if err != nil {
		return Identity{}, false
	}
	return Identity{
		Login:       strings.TrimSpace(user.Login),
		DisplayName: strings.TrimSpace(user.Name),
		AvatarURL:   strings.TrimSpace(user.AvatarURL),
	}, true
}

func (i *localIdentities) fromGitConfig(cwd string) Identity {
	return Identity{
		DisplayName: i.configValue(cwd, "user.name"),
		Email:       i.configValue(cwd, "user.email"),
	}
}

func (i *localIdentities) configValue(
	cwd string,
	key string,
) string {
	out, err := i.cli.Run(run.NewCall(run.ToolGit, cwd, "config", key))
	if err != nil {
		return ""
	}
	return strings.TrimSpace(out)
}

func (i *localIdentities) avatarOf(identity Identity) string {
	source := i.avatarSource(identity)
	if source == "" {
		return ""
	}
	dataURL, err := i.avatars.DataURLFrom(source)
	if err != nil {
		return ""
	}
	return dataURL
}

func (i *localIdentities) avatarSource(identity Identity) string {
	if identity.AvatarURL != "" {
		return identity.AvatarURL
	}
	return avatar.LoginAvatarURL(identity.Login)
}
