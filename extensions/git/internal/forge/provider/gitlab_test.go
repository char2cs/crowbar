package provider_test

import (
	"testing"

	"github.com/char2cs/crowbar/extensions/git/internal/fake/expect"

	"github.com/char2cs/crowbar/extensions/git/internal/forge/double"
	"github.com/char2cs/crowbar/extensions/git/internal/forge/provider"
	"github.com/char2cs/crowbar/extensions/git/internal/forge/pull"
	"github.com/char2cs/crowbar/extensions/git/internal/forge/run"
)

const glabAvatar = "glab api projects/:id --jq .namespace.avatar_url"

func TestGitLabProtectedBranchesAndAvatar(t *testing.T) {
	exec := double.NewExec()
	exec.Ok(double.GlabBranch, "main\n")
	exec.Ok(glabAvatar, "https://avatars/y\n")
	gitlab := provider.NewGitLab(run.NewCLIRunner(exec))
	branches, err := gitlab.ProtectedBranches(double.Repo)
	expect.Equal(t, err, nil)
	expect.Equal(t, branches, []string{"main"})
	avatar, err := gitlab.OwnerAvatarURL(double.Repo)
	expect.Equal(t, err, nil)
	expect.Equal(t, avatar, "https://avatars/y")
}

func TestGitLabMergeRequestsMapToPullRequests(t *testing.T) {
	exec := double.NewExec()
	exec.Ok(double.GlabPRList, `[{"iid":7,"state":"opened","web_url":"u","title":"t","source_branch":"feature","target_branch":"main"}]`)
	exec.Ok(double.GlabOpen, `[{"iid":8,"state":"merged","source_branch":"h","target_branch":"main"}]`)
	gitlab := provider.NewGitLab(run.NewCLIRunner(exec))
	info, err := gitlab.PullRequestForBranch(double.Repo, "feature")
	expect.Equal(t, err, nil)
	expect.Equal(t, info, &pull.PRInfo{Number: 7, Status: "open", URL: "u", Title: "t", TargetBranch: "main"})
	open, err := gitlab.OpenPullRequests(double.Repo)
	expect.Equal(t, err, nil)
	expect.Equal(t, open, []pull.PRLink{{Number: 8, Status: "merged", Head: "h", Base: "main"}})
}

func TestGitLabFailuresAreWrapped(t *testing.T) {
	exec := double.NewExec()
	exec.Missing(double.GlabBranch)
	exec.Missing(glabAvatar)
	exec.Missing(double.GlabPRList)
	exec.Ok(double.GlabOpen, "not json")
	gitlab := provider.NewGitLab(run.NewCLIRunner(exec))
	if _, err := gitlab.ProtectedBranches(double.Repo); err == nil {
		t.Fatal("ProtectedBranches succeeded")
	}
	if _, err := gitlab.OwnerAvatarURL(double.Repo); err == nil {
		t.Fatal("OwnerAvatarURL succeeded")
	}
	if _, err := gitlab.PullRequestForBranch(double.Repo, "feature"); err == nil {
		t.Fatal("PullRequestForBranch succeeded")
	}
	if _, err := gitlab.OpenPullRequests(double.Repo); err == nil {
		t.Fatal("OpenPullRequests succeeded")
	}
}
