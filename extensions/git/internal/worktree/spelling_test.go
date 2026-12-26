package worktree_test

import (
	"context"
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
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

func TestAStoredFolderMovedBehindALinkKeepsItsWorktree(t *testing.T) {
	home := newMovedHome(t)
	moved := home.managed + "-moved"
	requireEqual(t, os.Rename(home.managed, moved), nil)
	requireEqual(t, os.Symlink(moved, home.managed), nil)
	machine(t, home.repo, "worktree", "repair", moved)

	holder := holderOf(t, home.service(&machineRunner{}, home.managed), home.repo, "side")

	requireEqual(t, holder, checkout.Holder{Kind: checkout.HeldByManaged, Path: home.managed})
}

func TestAStoredPlainDirectoryInsideAWorktreeNeverClaimsIt(t *testing.T) {
	home := newMovedHome(t)
	repo, other := realPath(t, home.repo), realPath(t, home.other)
	hollow := filepath.Join(other, "other")
	requireEqual(t, os.Mkdir(hollow, 0o700), nil)

	entries, err := home.service(&machineRunner{}, hollow).List(repo)

	requireEqual(t, err, nil)
	requireEqual(t, entries[1].Path == hollow || entries[2].Path == hollow, false)
}

func TestAnEntryStoredExactlyIsNeverRenamed(t *testing.T) {
	home := newMovedHome(t)
	repo, other := realPath(t, home.repo), realPath(t, home.other)
	alias := filepath.Join(filepath.Dir(repo), "alias")
	requireEqual(t, os.Symlink(other, alias), nil)

	entries, err := home.service(&machineRunner{}, other, alias).List(repo)

	requireEqual(t, err, nil)
	requireEqual(t, slices.ContainsFunc(entries, func(entry checkout.Entry) bool { return entry.Path == alias }), false)
}

type countingRunner struct {
	machineRunner
	broken bool
}

func (c *countingRunner) Run(request port.Request) (
	result port.Result,
	err error,
) {
	asksRoot := slices.Contains(request.Args, "--work-tree=.")
	failing := c.broken && asksRoot
	if failing {
		c.calls = append(c.calls, request.Args[0])
		return port.Result{}, errors.New("root unavailable")
	}
	return c.machineRunner.Run(request)
}

type rootQuestionCase struct {
	name   string
	broken bool
}

func (tc rootQuestionCase) run(t *testing.T) {
	home := newMovedHome(t)
	repo, other := realPath(t, home.repo), realPath(t, home.other)
	runner := &countingRunner{broken: tc.broken}
	service := worktree.New(runner, &recorder{}, rootsOf(filepath.Join(filepath.Dir(repo), "app")), fake.OwnedWorktrees(), fake.DiskPaths{})
	entries, err := service.List(repo)
	requireEqual(t, err, nil)

	for range 3 {
		holder, held := service.HolderIn(repo, entries, "extra")
		requireEqual(t, held, nil)
		requireEqual(t, holder, checkout.Holder{Kind: checkout.HeldByExternal, Path: other})
	}

	requireEqual(t, len(runner.calls), 2)
	service.Forget()
	_, err = service.HolderIn(repo, entries, "extra")
	requireEqual(t, err, nil)
	requireEqual(t, len(runner.calls), 3)
}

func TestTheRootIsAskedOncePerOperationAndItsFailureKeepsGitsPath(t *testing.T) {
	cases := []rootQuestionCase{
		{name: "answered"},
		{name: "unanswered", broken: true},
	}
	for _, tc := range cases {
		t.Run(tc.name, tc.run)
	}
}

func TestRemovingAStoredFolderThatBecameALinkLeavesTheWorktreeItPointsAt(t *testing.T) {
	home := newMovedHome(t)
	requireEqual(t, os.RemoveAll(home.managed), nil)
	machine(t, home.repo, "worktree", "prune")
	requireEqual(t, os.Symlink(home.other, home.managed), nil)

	paths := fake.DiskPaths{Granted: []string{home.managed}}
	service := worktree.New(&machineRunner{}, &recorder{}, rootsOf(filepath.Dir(home.repo)), fake.OwnedWorktrees(home.managed), paths)

	requireEqual(t, service.ForceRemove(home.repo, home.managed), nil)

	_, err := os.Stat(home.other)
	requireEqual(t, err, nil)
}

type standingCase struct {
	name     string
	linkHome bool
	gone     bool
}

func (tc standingCase) run(t *testing.T) {
	home := newMovedHome(t)
	managed := home.managed
	if !tc.linkHome {
		managed = realPath(t, managed)
	}
	granted := fake.DiskPaths{Granted: []string{managed}}
	if tc.gone {
		requireEqual(t, os.RemoveAll(managed), nil)
	}
	service := worktree.New(&machineRunner{}, &recorder{}, rootsOf(filepath.Dir(managed)), fake.OwnedWorktrees(managed), granted)

	requireEqual(t, service.ForceRemove(home.repo, managed), nil)

	entries, err := service.List(home.repo)
	requireEqual(t, err, nil)
	requireEqual(t, len(entries), 2)
}

func TestRemovalTakesCrowbarsOwnWorktreeWhereverItsParentsLead(t *testing.T) {
	cases := []standingCase{
		{name: "ordinary"},
		{name: "home reached through a link", linkHome: true},
		{name: "already deleted and refused", gone: true},
	}
	for _, tc := range cases {
		t.Run(tc.name, tc.run)
	}
}

func TestAStoredFolderIsAskedAboutOncePerOperation(t *testing.T) {
	home := newMovedHome(t)
	repo, other := realPath(t, home.repo), realPath(t, home.other)
	stored := filepath.Join(filepath.Dir(repo), "stored-elsewhere")
	requireEqual(t, os.Mkdir(stored, 0o700), nil)
	runner := &machineRunner{}
	service := home.service(runner, other, stored)

	for range 3 {
		_, err := service.List(repo)
		requireEqual(t, err, nil)
	}
	requireEqual(t, len(runner.calls), 4)

	service.Forget()
	_, err := service.List(repo)
	requireEqual(t, err, nil)
	requireEqual(t, len(runner.calls), 6)
}
