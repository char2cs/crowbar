package checkout_test

import (
	"errors"
	"os"
	"path/filepath"
	"strconv"
	"testing"
	"time"

	"github.com/char2cs/crowbar/extensions/git/internal/checkout"
	"github.com/char2cs/crowbar/extensions/git/internal/checkout/note"
	"github.com/char2cs/crowbar/extensions/git/internal/checkout/port"
	"github.com/char2cs/crowbar/extensions/git/internal/cli"
	"github.com/char2cs/crowbar/extensions/git/internal/forge/kind"
	"github.com/char2cs/crowbar/extensions/git/internal/forge/locate"
	hostclock "github.com/char2cs/crowbar/extensions/git/internal/host/clock"
	hostfs "github.com/char2cs/crowbar/extensions/git/internal/host/fs"
	hostprocess "github.com/char2cs/crowbar/extensions/git/internal/host/process"
	"github.com/char2cs/crowbar/extensions/git/internal/host/storage/kv"
	"github.com/char2cs/crowbar/extensions/git/internal/hosting/record"
	wiregit "github.com/char2cs/crowbar/extensions/git/internal/wire"
	wirebranchimport "github.com/char2cs/crowbar/extensions/git/internal/wire/branchimport"
	"github.com/char2cs/crowbar/extensions/git/internal/worktree"
	"github.com/char2cs/crowbar/extensions/git/tests/fake"
	fakeclock "github.com/char2cs/crowbar/extensions/git/tests/fake/clock"
	"github.com/char2cs/crowbar/extensions/git/tests/fake/fault"
	fakefs "github.com/char2cs/crowbar/extensions/git/tests/fake/fs"
	fakeprocess "github.com/char2cs/crowbar/extensions/git/tests/fake/process"
	fakestorage "github.com/char2cs/crowbar/extensions/git/tests/fake/storage"
	"github.com/char2cs/crowbar/extensions/guest/invocation"
	"github.com/char2cs/crowbar/extensions/guest/problem"
	"github.com/char2cs/crowbar/extensions/guest/slot"
)

const (
	space      = "s1"
	repository = "acme/api"
)

type rig struct {
	t       *testing.T
	repo    *fake.Repo
	origin  string
	allot   string
	marker  string
	book    note.Book
	pulls   map[int]record.PullRequest
	service checkout.Service
	paths   int
}

func (r *rig) Named(
	_ string,
	name string,
) (
	found locate.Repository,
	err error,
) {
	if name != repository {
		return found, problem.Error{Kind: problem.KindNotFound, Message: "unknown"}
	}
	return locate.Repository{Root: r.repo.Dir(), Slug: repository, Host: "github.com", Name: repository, Kind: kind.GitHub}, nil
}

func (r *rig) All(string) (
	all []locate.Repository,
	err error,
) {
	found, err := r.Named(space, repository)
	return []locate.Repository{found}, err
}

func (r *rig) AllocatePath(
	_ string,
	hint string,
) (
	path string,
	err error,
) {
	r.paths++
	return filepath.Join(r.allot, hint+"."+strconv.Itoa(r.paths)), nil
}

func (r *rig) PullRequest(number int) (
	found record.PullRequest,
	err error,
) {
	found, held := r.pulls[number]
	if !held {
		return found, problem.Failed("no such pull request")
	}
	return found, nil
}

func (r *rig) Make(
	_ string,
	_ string,
	branch string,
	base string,
) (
	path string,
	err error,
) {
	path, err = r.AllocatePath(space, branch)
	r.repo.Git("worktree", "add", path, "-b", branch, base)
	return path, err
}

func (r *rig) open(locate.Repository) (
	inspector port.Inspector,
	err error,
) {
	return r, nil
}

func newRig(t *testing.T) (r *rig) {
	t.Helper()
	fixedNow := time.Date(2026, time.January, 1, 0, 0, 0, 0, time.UTC)
	repo := fake.NewRepo(t)
	r = &rig{
		t:      t,
		repo:   repo,
		origin: filepath.Join(t.TempDir(), "origin.git"),
		allot:  t.TempDir(),
		marker: filepath.Join(t.TempDir(), "hook-ran"),
		book:   note.New(kv.New(fakestorage.Table(fakestorage.NewStorage(fault.NewFaults())))),
		pulls:  map[int]record.PullRequest{},
	}
	repo.Git("init", "--bare", "--quiet", "--initial-branch=main", r.origin)
	repo.Git("remote", "add", "origin", r.origin)
	repo.Git("push", "--quiet", "origin", "main")
	r.publish(7, "feat")
	runner := cli.New(
		hostprocess.New(fakeprocess.Table(repo.Process())),
		hostclock.New(fakeclock.Table(fakeclock.New(fixedNow))),
		hostfs.New(fakefs.Table(fakefs.NewFs(fault.NewFaults(), fakeclock.New(fixedNow)))),
	)
	quiet := checkout.Hookless(runner)
	worktrees := worktree.New(
		wiregit.NewWorktree(quiet), r, func() []string { return []string{r.allot} }, fake.OwnedWorktrees(), fake.DiskPaths{},
	)
	r.service = checkout.New(checkout.Deps{
		Finder:    r,
		Git:       runner,
		Defaults:  wirebranchimport.NewDefaults(wiregit.NewGit(quiet)),
		Worktrees: worktrees,
		Keeper:    note.NewKeeper(r.book, worktrees),
		Book:      r.book,
		Allocator: r,
		Rows:      r,
		Open:      r.open,
	})
	return r
}

func (r *rig) Warn(message string) {
	r.t.Log(message)
}

func (r *rig) publishFork(
	number int,
	branch string,
) {
	r.publish(number, branch)
	pull := r.pulls[number]
	pull.Fork = true
	r.pulls[number] = pull
}

func (r *rig) publish(
	number int,
	branch string,
) {
	r.repo.Git("switch", "--quiet", "-c", branch)
	r.repo.Write(branch+".txt", branch)
	r.repo.Git("add", "--all")
	r.repo.Git("commit", "--quiet", "-m", branch)
	r.repo.Git("push", "--quiet", "origin", branch, branch+":refs/pull/"+strconv.Itoa(number)+"/head")
	r.pulls[number] = record.PullRequest{Number: number, Branch: branch, Commit: r.repo.Git("rev-parse", "HEAD")}
	r.repo.Git("switch", "--quiet", "main")
	r.repo.Git("branch", "--quiet", "-D", branch)
}

func (r *rig) hostile() {
	r.t.Helper()
	hooks := filepath.Join(r.repo.Dir(), "hooks-in-the-tree")
	script := "#!/bin/sh\necho ran >> " + r.marker + "\n"
	for _, dir := range []string{hooks, filepath.Join(r.repo.Dir(), ".git", "hooks")} {
		r.writeHooks(dir, script)
	}
	r.repo.Git("config", "core.hooksPath", hooks)
}

func (r *rig) writeHooks(
	dir string,
	script string,
) {
	r.t.Helper()
	if err := os.MkdirAll(dir, 0o750); err != nil {
		r.t.Fatal(err)
	}
	for _, name := range []string{"post-checkout", "pre-commit", "commit-msg", "post-commit", "pre-push", "reference-transaction"} {
		if err := os.WriteFile(filepath.Join(dir, name), []byte(script), 0o700); err != nil {
			r.t.Fatal(err)
		}
	}
}

func (r *rig) requireNoHookRan() {
	r.t.Helper()
	if _, err := os.Stat(r.marker); !errors.Is(err, os.ErrNotExist) {
		r.t.Fatalf("a hook of the repository ran: %v", err)
	}
}

func (r *rig) serve(
	function string,
	args string,
) (
	result string,
	err error,
) {
	handler := r.service.Serves()[slot.ServeKey{Interface: checkout.Interface, Function: function}]
	return handler(invocation.Call{SpaceID: space}, args)
}

func requireKind(
	t *testing.T,
	err error,
	want problem.ErrorKind,
) {
	t.Helper()
	var told problem.Error
	if !errors.As(err, &told) || told.Kind != want {
		t.Fatalf("err = %v, want %s", err, want)
	}
}

func TestArgumentsThatAreNotJSONAreRefused(t *testing.T) {
	_, err := newRig(t).serve("check-out-pull-request", "{")
	requireKind(t, err, problem.KindInvalid)
}
