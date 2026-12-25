package worktree_test

import (
	"context"
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"testing"

	"github.com/char2cs/crowbar/extensions/git/tests/fake"

	"github.com/char2cs/crowbar/extensions/git/internal/worktree"
	"github.com/char2cs/crowbar/extensions/git/internal/worktree/checkout"
	"github.com/char2cs/crowbar/extensions/git/internal/worktree/port"
)

type machineRunner struct {
	calls []string
}

func (m *machineRunner) Run(request port.Request) (
	result port.Result,
	err error,
) {
	m.calls = append(m.calls, request.Args[0])
	command := exec.CommandContext(context.Background(), "git", request.Args...)
	command.Dir = request.Cwd
	out, err := command.Output()
	var exit *exec.ExitError
	if errors.As(err, &exit) {
		return port.Result{ExitCode: exit.ExitCode(), Stderr: string(exit.Stderr)}, nil
	}
	return port.Result{Stdout: string(out)}, err
}

func machine(
	t *testing.T,
	dir string,
	args ...string,
) {
	t.Helper()
	ran, err := (&machineRunner{}).Run(port.Request{Cwd: dir, Args: args})
	if err != nil || ran.ExitCode != 0 {
		t.Fatalf("git %v in %s: %v %s", args, dir, err, ran.Stderr)
	}
}

type movedHome struct {
	repo    string
	managed string
	other   string
}

func newMovedHome(t *testing.T) (
	home movedHome,
) {
	t.Helper()
	base, err := filepath.EvalSymlinks(t.TempDir())
	requireEqual(t, err, nil)
	disk, stored := filepath.Join(base, "disk"), filepath.Join(base, "stored")
	requireEqual(t, os.MkdirAll(filepath.Join(disk, "app"), 0o700), nil)
	requireEqual(t, os.Symlink(disk, stored), nil)
	home = movedHome{
		repo:    filepath.Join(stored, "app"),
		managed: filepath.Join(stored, "managed"),
		other:   filepath.Join(stored, "other"),
	}
	machine(t, home.repo, "init", "-q", "-b", "main")
	machine(t, home.repo, "-c", "user.name=t", "-c", "user.email=t@example.com", "commit", "-q", "--allow-empty", "-m", "first")
	machine(t, home.repo, "worktree", "add", "-q", "-b", "side", home.managed)
	machine(t, home.repo, "worktree", "add", "-q", "-b", "extra", home.other)
	return home
}

func (h movedHome) service(
	runner *machineRunner,
	owned ...string,
) (
	service *worktree.Service,
) {
	service = worktree.New(runner, &recorder{}, rootsOf(filepath.Dir(h.repo)), fake.OwnedWorktrees(owned...), fake.DiskPaths{})
	return service
}

func holderOf(
	t *testing.T,
	service *worktree.Service,
	repo string,
	branch string,
) (
	holder checkout.Holder,
) {
	t.Helper()
	holder, err := service.ResolveHolder(repo, branch)
	requireEqual(t, err, nil)
	return holder
}

func TestListNamesStoredFoldersBehindALaterLinkAsTheyAreStored(t *testing.T) {
	home := newMovedHome(t)
	service := home.service(&machineRunner{}, home.managed)

	requireEqual(t, holderOf(t, service, home.repo, "main"), checkout.Holder{Kind: checkout.HeldByHome, Path: home.repo})
	requireEqual(t, holderOf(t, service, home.repo, "side"), checkout.Holder{Kind: checkout.HeldByManaged, Path: home.managed})
}

func TestRemovalBehindALaterLinkTakesTheStoredWorktreeAndNeverTheMainCheckout(t *testing.T) {
	home := newMovedHome(t)
	service := home.service(&machineRunner{}, home.managed)

	requireEqual(t, service.ForceRemove(home.repo, home.repo), nil)
	requireEqual(t, service.ForceRemove(home.repo, home.managed), nil)

	entries, err := service.List(home.repo)
	requireEqual(t, err, nil)
	requireEqual(t, len(entries), 2)
	requireEqual(t, entries[0].Path, home.repo)
	requireEqual(t, entries[1].Branch, "extra")
}

func TestAStoredFolderInsideTheMainCheckoutNeverClaimsIt(t *testing.T) {
	home := newMovedHome(t)
	hollow := filepath.Join(home.repo, "app")
	requireEqual(t, os.Mkdir(hollow, 0o700), nil)

	entries, err := home.service(&machineRunner{}, hollow).List(home.repo)

	requireEqual(t, err, nil)
	requireEqual(t, entries[0].Path, home.repo)
}

func realPath(
	t *testing.T,
	path string,
) (
	resolved string,
) {
	t.Helper()
	resolved, err := filepath.EvalSymlinks(path)
	requireEqual(t, err, nil)
	return resolved
}

func TestListAsksGitNothingMoreWhenEveryStoredFolderIsListed(t *testing.T) {
	home := newMovedHome(t)
	repo := realPath(t, home.repo)
	managed, other := realPath(t, home.managed), realPath(t, home.other)
	gone := filepath.Join(filepath.Dir(repo), "gone", "managed")
	runner := &machineRunner{}

	_, err := home.service(runner, managed, other, gone).List(repo)

	requireEqual(t, err, nil)
	requireEqual(t, runner.calls, []string{"worktree"})
}

func TestListDoesNotAskAboutADeletedStoredFolder(t *testing.T) {
	home := newMovedHome(t)
	repo := realPath(t, home.repo)
	managed := realPath(t, home.managed)
	gone := filepath.Join(filepath.Dir(repo), "gone", "other")
	runner := &machineRunner{}

	_, err := home.service(runner, managed, gone).List(repo)

	requireEqual(t, err, nil)
	requireEqual(t, runner.calls, []string{"worktree"})
}

func TestAnExternalHolderUnderALinkedRootIsNamedInItsSpelling(t *testing.T) {
	home := newMovedHome(t)
	root := filepath.Dir(home.repo)

	holder := holderOf(t, home.service(&machineRunner{}), home.repo, "extra")

	requireEqual(t, holder, checkout.Holder{Kind: checkout.HeldByExternal, Path: home.other})
	requireEqual(t, holder.Detachable(root), true)
}

func TestSpelledSaysWhyARootCannotBeResolved(t *testing.T) {
	home := newMovedHome(t)

	_, err := home.service(&machineRunner{}).Spelled(home.repo, home.repo+"-missing", realPath(t, home.repo))

	requireEqual(t, err == nil, false)
}
