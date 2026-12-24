package branchout_test

import (
	"cmp"
	"strings"
	"testing"

	"github.com/char2cs/crowbar/extensions/git/internal/branchout/rename"
	"github.com/char2cs/crowbar/extensions/git/internal/guest/problem"
	"github.com/char2cs/crowbar/extensions/git/tests/fake/fault"
	fakefolder "github.com/char2cs/crowbar/extensions/git/tests/fake/folder"
)

func TestSetBranchNameRenamesTheBranchAndRedrawsTheFolder(t *testing.T) {
	r := newRig(t)
	key, path := r.worktree()
	outcome, err := r.service.SetBranchName(r.callAt(key), `{"name":" feat/new "}`)
	if err != nil {
		t.Fatalf("SetBranchName: %v", err)
	}
	requireEqual(t, outcome.Result.Text, "Branch renamed to: feat/new")
	requireEqual(t, r.repo.Git("-C", path, "symbolic-ref", "--short", "HEAD"), "feat/new")
	folder, found := r.folder(key)
	if !found {
		t.Fatalf("folder %s is gone", key)
	}
	requireEqual(t, folder.Spec.Style.Label, "feat/new")
	requireEqual(t, *folder.Spec.Path, path)
	requireEqual(t, key, repoPrefix+r.repo.Dir()+worktreeMark+path)
	requireEqual(t, len(r.chips.refreshed), 1)
	requireEqual(t, r.chips.refreshed[0], key)
}

func TestSetBranchNameRenamesABranchRowThatGotItsOwnFolder(t *testing.T) {
	r := newRig(t)
	key, path := r.placedBranch()
	if _, err := r.service.SetBranchName(r.callAt(key), `{"name":"feat/new"}`); err != nil {
		t.Fatalf("SetBranchName: %v", err)
	}
	requireEqual(t, r.repo.Git("-C", path, "symbolic-ref", "--short", "HEAD"), "feat/new")
	folder, _ := r.folder(key)
	requireEqual(t, folder.Spec.Style.Label, "feat/new")
}

func TestSetBranchNameWithTheSameNameChangesNothing(t *testing.T) {
	r := newRig(t)
	key, _ := r.worktree()
	before, _ := r.folder(key)
	if _, err := r.service.SetBranchName(r.callAt(key), `{"name":"`+oldBranch+`"}`); err != nil {
		t.Fatalf("SetBranchName: %v", err)
	}
	after, _ := r.folder(key)
	requireEqual(t, after.Rev, before.Rev)
	requireEqual(t, len(r.chips.refreshed), 0)
}

type renameRefusal struct {
	name  string
	where func(s sandbox) string
	want  problem.ErrorKind
	text  string
	as    string
}

func TestSetBranchNameRefusals(t *testing.T) {
	tests := []renameRefusal{
		{name: "outside a repository", where: elsewhere, want: problem.KindRefused, text: notInRepository},
		{name: "an adopted checkout", where: repoRoot, want: problem.KindRefused, text: "adopted checkout"},
		{name: "a branch with no worktree yet", where: unborn, want: problem.KindRefused, text: "no worktree yet"},
		{name: "a locked worktree", where: locked, want: problem.KindRefused, text: "locked"},
		{name: "a name another branch holds", where: taken, want: problem.KindRefused, text: `"taken" already exists`},
		{name: "a name another branch holds in another case", where: taken, as: "Taken", want: problem.KindRefused, text: `"Taken" already exists`},
		{name: "a worktree with no folder", where: unlisted, want: problem.KindNotFound, text: "no folder"},
		{name: "a detached worktree", where: detached, want: problem.KindRefused, text: "not on a branch"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			requireRenameRefused(t, tt)
		})
	}
}

func requireRenameRefused(
	t *testing.T,
	tt renameRefusal,
) {
	t.Helper()
	r := newRig(t)
	key, _ := r.worktree()
	_, err := r.service.SetBranchName(r.callAt(tt.where(sandbox{r: r, key: key})), `{"name":"`+cmp.Or(tt.as, "taken")+`"}`)
	requireKind(t, err, tt.want)
	if !strings.Contains(err.Error(), tt.text) {
		t.Fatalf("err = %v, want %q", err, tt.text)
	}
	requireEqual(t, len(r.chips.refreshed), 0)
}

type sandbox struct {
	r   *rig
	key string
}

func elsewhere(_ sandbox) string {
	return "folder-1"
}

func repoRoot(s sandbox) string {
	return s.r.repoKey()
}

func unborn(s sandbox) string {
	return s.r.repoKey() + branchMark + oldBranch
}

func locked(s sandbox) string {
	s.r.locks.locked[s.key] = true
	return s.key
}

func taken(s sandbox) string {
	s.r.repo.Git("branch", "taken")
	return s.key
}

func unlisted(s sandbox) string {
	if err := s.r.host.Folders.Remove(spaceID, s.key); err != nil {
		s.r.t.Fatalf("remove: %v", err)
	}
	return s.key
}

func detached(s sandbox) string {
	_, path, _ := strings.Cut(s.key, worktreeMark)
	s.r.repo.Git("-C", path, "checkout", "--detach")
	return s.key
}

func TestSetBranchNameReportsInfrastructureFailures(t *testing.T) {
	tests := []fault.CallName{fault.CallFoldersList, fault.CallFoldersUpsert}
	for _, failure := range tests {
		t.Run(string(failure), func(t *testing.T) {
			requireRenameFails(t, failure)
		})
	}
}

func requireRenameFails(
	t *testing.T,
	failure fault.CallName,
) {
	t.Helper()
	r := newRig(t)
	key, _ := r.worktree()
	r.fail(failure)
	if _, err := r.service.SetBranchName(r.callAt(key), `{"name":"x"}`); err == nil {
		t.Fatal("SetBranchName should report the failure")
	}
	requireEqual(t, len(r.chips.refreshed), 0)
}

func TestSetBranchNameReportsGitFailures(t *testing.T) {
	r := newRig(t)
	key, _ := r.worktree()
	r.git.failure = problem.Failed("no process")
	if _, err := r.service.SetBranchName(r.callAt(key), `{"name":"x"}`); err == nil {
		t.Fatal("SetBranchName should report the failure")
	}
}

func TestNamesAreTrimmed(t *testing.T) {
	r := newRig(t)
	if _, err := r.service.BranchOut(r.call(), `{"name":"  fix-login "}`); err != nil {
		t.Fatalf("BranchOut: %v", err)
	}
	r.requireQueued("fix-login")
}

func TestMalformedArgumentsAreInvalid(t *testing.T) {
	tests := []string{`{"name":`, `[]`, `{"name":3}`}
	for _, args := range tests {
		t.Run(args, func(t *testing.T) {
			r := newRig(t)
			_, err := r.service.BranchOut(r.call(), args)
			requireKind(t, err, problem.KindInvalid)
			r.requireNothingQueued()
		})
	}
}

func TestSetBranchNameNeedsAName(t *testing.T) {
	tests := []string{``, `{}`, `{"name":"  "}`, `{`}
	for _, args := range tests {
		t.Run(args, func(t *testing.T) {
			r := newRig(t)
			key, _ := r.worktree()
			_, err := r.service.SetBranchName(r.callAt(key), args)
			requireKind(t, err, problem.KindInvalid)
		})
	}
}

func TestNameCodec(t *testing.T) {
	name, err := rename.DecodeName(`{"name":"  fix-login "}`)
	if err != nil {
		t.Fatalf("decode: %v", err)
	}
	requireEqual(t, name, "fix-login")
	for _, raw := range []string{`{"name":`, `[]`, `{"name":3}`} {
		_, err = rename.DecodeName(raw)
		requireKind(t, err, problem.KindInvalid)
	}
}

func TestSetBranchNameRefusesABusyRowBeforeTouchingGit(t *testing.T) {
	r := newRig(t)
	key, path := r.worktree()
	held, _ := r.folder(key)
	busy := held.Spec
	busy.State = fakefolder.State{Phase: fakefolder.PhaseBusy, Detail: "Moving"}
	if _, err := r.host.Folders.Upsert(busy, nil); err != nil {
		t.Fatalf("upsert: %v", err)
	}
	_, err := r.service.SetBranchName(r.callAt(key), `{"name":"feat/new"}`)
	requireKind(t, err, problem.KindRefused)
	requireEqual(t, r.repo.Git("-C", path, "symbolic-ref", "--short", "HEAD"), oldBranch)
}

func TestSetBranchNameWritesOnlyTheLabel(t *testing.T) {
	r := newRig(t)
	key, _ := r.worktree()
	r.git.before = func(args []string) {
		if args[0] != "branch" {
			return
		}
		held, _ := r.folder(key)
		placed := held.Spec
		parent := "user:1"
		placed.Parent = &parent
		if _, err := r.host.Folders.Upsert(placed, nil); err != nil {
			t.Fatalf("upsert: %v", err)
		}
	}
	if _, err := r.service.SetBranchName(r.callAt(key), `{"name":"feat/new"}`); err != nil {
		t.Fatalf("SetBranchName: %v", err)
	}
	folder, _ := r.folder(key)
	if folder.Spec.Parent == nil || *folder.Spec.Parent != "user:1" {
		t.Fatalf("parent = %v, want the one set meanwhile", folder.Spec.Parent)
	}
	requireEqual(t, folder.Spec.Style.Label, "feat/new")
}
