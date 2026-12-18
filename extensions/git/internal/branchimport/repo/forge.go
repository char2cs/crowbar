package repo

import (
	"github.com/char2cs/crowbar/extensions/git/internal/forge/pull"
)

type Forge interface {
	ProtectedBranches(cwd string) []string
	OpenPullRequests(cwd string) []pull.PRLink
}
