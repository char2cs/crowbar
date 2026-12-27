package forge

import (
	forgekind "github.com/char2cs/crowbar/extensions/git/internal/forge/kind"
	forgepull "github.com/char2cs/crowbar/extensions/git/internal/forge/pull"
)

type Forge interface {
	Capability(cwd string) forgekind.Capability
	ProtectedBranches(cwd string) []string
	OwnerAvatarURL(cwd string) string
	PollOnView(
		cwd string,
		branch string,
	) (
		state forgepull.State,
		err error,
	)
	OpenPullRequests(cwd string) []forgepull.PRLink
	Survey(cwd string) (
		survey forgepull.Survey,
		err error,
	)
}
