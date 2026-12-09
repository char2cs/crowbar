package branchimport

import "github.com/char2cs/crowbar/extensions/git/internal/forge"

type Forge interface {
	ProtectedBranches(cwd string) []string
	OpenPullRequests(cwd string) []forge.PRLink
}
