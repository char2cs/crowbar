package provider_test

import (
	"testing"

	"github.com/char2cs/crowbar/extensions/git/internal/fake/expect"

	"github.com/char2cs/crowbar/extensions/git/internal/forge/double"
	"github.com/char2cs/crowbar/extensions/git/internal/forge/provider"
	"github.com/char2cs/crowbar/extensions/git/internal/forge/pull"
	"github.com/char2cs/crowbar/extensions/git/internal/forge/run"
)

func githubOver(
	exec *double.Exec,
	remote string,
) interface {
	ProtectedBranches(cwd string) ([]string, error)
	OwnerAvatarURL(cwd string) (string, error)
	PullRequestForBranch(cwd string, branch string) (*pull.PRInfo, error)
	OpenPullRequests(cwd string) ([]pull.PRLink, error)
} {
	return provider.NewGitHub(run.NewCLIRunner(exec), remote)
}

func TestGitHubProtectedBranchesAndAvatar(t *testing.T) {
	exec := double.NewExec()
	exec.Ok(double.GhBranches, "main\nrelease\n")
	exec.Ok(double.GhOwnerCall, " https://avatars/x \n")
	github := githubOver(exec, double.GithubURL)
	branches, err := github.ProtectedBranches(double.Repo)
	expect.Equal(t, err, nil)
	expect.Equal(t, branches, []string{"main", "release"})
	avatar, err := github.OwnerAvatarURL(double.Repo)
	expect.Equal(t, err, nil)
	expect.Equal(t, avatar, "https://avatars/x")
}

func TestGitHubRejectsARemoteThatIsNotAGitHubSlug(t *testing.T) {
	github := githubOver(double.NewExec(), "not a url")
	if _, err := github.ProtectedBranches(double.Repo); err == nil {
		t.Fatal("ProtectedBranches succeeded")
	}
	if _, err := github.OwnerAvatarURL(double.Repo); err == nil {
		t.Fatal("OwnerAvatarURL succeeded")
	}
}

func TestGitHubPullRequestForBranchAndOpenList(t *testing.T) {
	exec := double.NewExec()
	exec.Ok(double.GhPRList, `[{"number":3,"state":"OPEN","url":"u","title":"t","baseRefName":"main"}]`)
	exec.Ok(double.GhOpenList, `[{"number":4,"state":"OPEN","headRefName":"h","baseRefName":"main"}]`)
	github := githubOver(exec, double.GithubURL)
	info, err := github.PullRequestForBranch(double.Repo, "feature")
	expect.Equal(t, err, nil)
	expect.Equal(t, info, &pull.PRInfo{Number: 3, Status: "open", URL: "u", Title: "t", TargetBranch: "main"})
	open, err := github.OpenPullRequests(double.Repo)
	expect.Equal(t, err, nil)
	expect.Equal(t, open, []pull.PRLink{{Number: 4, Status: "open", Head: "h", Base: "main"}})
}

func TestGitHubListFailuresAreWrapped(t *testing.T) {
	exec := double.NewExec()
	exec.Missing(double.GhPRList)
	exec.Ok(double.GhOpenList, "not json")
	github := githubOver(exec, double.GithubURL)
	if _, err := github.PullRequestForBranch(double.Repo, "feature"); err == nil {
		t.Fatal("PullRequestForBranch succeeded")
	}
	if _, err := github.OpenPullRequests(double.Repo); err == nil {
		t.Fatal("OpenPullRequests succeeded")
	}
}
