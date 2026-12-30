package checkout_test

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/char2cs/crowbar/extensions/git/internal/checkout/record"
	"github.com/char2cs/crowbar/extensions/git/tests/fake/expect"
	"github.com/char2cs/crowbar/extensions/guest/problem"
)

func (r *rig) newBranch(branch string) (made record.Checkout) {
	r.t.Helper()
	result, err := r.serve("new-branch", `{"repository":"acme/api","branch":"`+branch+`"}`)
	if err != nil {
		r.t.Fatalf("new branch: %v", err)
	}
	if err = json.Unmarshal([]byte(result), &made); err != nil {
		r.t.Fatalf("decode %s: %v", result, err)
	}
	return made
}

func (r *rig) edit(
	dir string,
	name string,
) {
	r.t.Helper()
	if err := os.WriteFile(filepath.Join(dir, name), []byte(name), 0o600); err != nil {
		r.t.Fatal(err)
	}
}

func (r *rig) push(
	path string,
	title string,
) (
	result string,
	err error,
) {
	return r.serve("commit-and-push", `{"path":"`+path+`","title":"`+title+`","text":"-n why"}`)
}

func (r *rig) onOrigin(ref string) string {
	return r.repo.Git("--git-dir="+r.origin, "log", "-1", "--format=%s%n%b", ref)
}

func TestCommitAndPushGoesToTheBranchTheCheckoutCameFrom(t *testing.T) {
	r := newRig(t)
	r.hostile()
	made := r.checkOut(checkOutSeven)
	r.edit(made.Path, "fix.txt")
	_, err := r.push(made.Path, "--amend")
	expect.Equal(t, err, nil)
	expect.Equal(t, strings.TrimSpace(r.onOrigin("refs/heads/feat")), "--amend\n-n why")
	r.requireNoHookRan()
}

func TestANewBranchIsPushedUnderItsOwnName(t *testing.T) {
	r := newRig(t)
	made := r.newBranch("topic")
	expect.Equal(t, made.Branch, "topic")
	expect.Equal(t, made.Repository, repository)
	r.edit(made.Path, "new.txt")
	_, err := r.push(made.Path, "add")
	expect.Equal(t, err, nil)
	expect.Equal(t, strings.TrimSpace(r.onOrigin("refs/heads/topic")), "add\n-n why")
	held, found, err := r.book.Find(space, made.Path)
	expect.Equal(t, err, nil)
	expect.Equal(t, found, true)
	expect.Equal(t, held.Detached, false)
}

func TestAPushNeverOverwritesWhatSomebodyElsePushed(t *testing.T) {
	r := newRig(t)
	mine, theirs := r.checkOut(checkOutSeven), r.checkOut(checkOutSeven)
	r.edit(theirs.Path, "theirs.txt")
	_, err := r.push(theirs.Path, "first")
	expect.Equal(t, err, nil)
	r.edit(mine.Path, "mine.txt")
	_, err = r.push(mine.Path, "second")
	requireKind(t, err, problem.KindConflict)
	expect.Equal(t, strings.TrimSpace(r.onOrigin("refs/heads/feat")), "first\n-n why")
}

type refusedPush struct {
	name  string
	setup func(r *rig) (path string)
	title string
	kind  problem.ErrorKind
}

func (tc refusedPush) run(t *testing.T) {
	r := newRig(t)
	before := r.onOrigin("refs/heads/main")
	_, err := r.push(tc.setup(r), tc.title)
	requireKind(t, err, tc.kind)
	expect.Equal(t, r.onOrigin("refs/heads/main"), before)
}

func TestSomePushesAreRefused(t *testing.T) {
	cases := []refusedPush{
		{"a directory not made here", func(r *rig) string { return r.repo.Dir() }, "t", problem.KindRefused},
		{"no title", func(r *rig) string { return r.checkOut(checkOutSeven).Path }, "", problem.KindInvalid},
		{"nothing changed", func(r *rig) string { return r.checkOut(checkOutSeven).Path }, "t", problem.KindInvalid},
		{"the main branch", func(r *rig) string {
			r.publish(9, "other")
			pull := r.pulls[9]
			pull.Branch = "main"
			r.pulls[9] = pull
			made := r.checkOut(`{"repository":"acme/api","number":9}`)
			r.edit(made.Path, "x")
			return made.Path
		}, "t", problem.KindRefused},
	}
	for _, tc := range cases {
		t.Run(tc.name, tc.run)
	}
}

type refusedBranch struct {
	name   string
	branch string
}

func (tc refusedBranch) run(t *testing.T) {
	r := newRig(t)
	_, err := r.serve("new-branch", `{"repository":"acme/api","branch":"`+tc.branch+`"}`)
	requireKind(t, err, problem.KindInvalid)
	expect.Equal(t, r.paths, 0)
}

func TestABranchNameThatCannotBeNewIsRefused(t *testing.T) {
	cases := []refusedBranch{
		{"empty", ""},
		{"looks like an option", "-f"},
		{"not a ref", "a..b"},
		{"the main branch", "main"},
		{"already on the server", "feat"},
	}
	for _, tc := range cases {
		t.Run(tc.name, tc.run)
	}
}

func TestAPushThatCannotReachTheRemoteSaysSo(t *testing.T) {
	r := newRig(t)
	made := r.checkOut(checkOutSeven)
	r.edit(made.Path, "x")
	r.repo.Git("remote", "set-url", "--push", "origin", "http://127.0.0.1:1/a/b.git")
	_, err := r.push(made.Path, "t")
	requireKind(t, err, problem.KindUnavailable)
}

type movedCase struct {
	name  string
	setup func(r *rig) (path string)
	to    string
}

func (tc movedCase) run(t *testing.T) {
	r := newRig(t)
	path := tc.setup(r)
	r.edit(path, "more")
	before := r.repo.Git("--git-dir="+r.origin, "for-each-ref")
	_, err := r.push(path, "t")
	if tc.to == "" {
		requireKind(t, err, problem.KindRefused)
		expect.Equal(t, r.repo.Git("--git-dir="+r.origin, "for-each-ref"), before)
		return
	}
	expect.Equal(t, err, nil)
	expect.Equal(t, strings.TrimSpace(r.onOrigin("refs/heads/"+tc.to)), "t\n-n why")
}

func checkedOutThen(args ...string) func(r *rig) string {
	return func(r *rig) string {
		path := r.checkOut(checkOutSeven).Path
		r.repo.Git(append([]string{"-C", path}, args...)...)
		return path
	}
}

func TestOnlyWhatStandsWhereItWasLeftIsPushed(t *testing.T) {
	cases := []movedCase{
		{"a checkout moved onto a branch", checkedOutThen("switch", "--quiet", "-c", "elsewhere"), ""},
		{"a checkout moved to another history", checkedOutThen("checkout", "--quiet", "--orphan", "other"), ""},
		{"a checkout moved back", checkedOutThen("checkout", "--quiet", "--detach", "HEAD~1"), ""},
		{"a row switched to another branch", func(r *rig) string {
			path := r.newBranch("topic").Path
			r.repo.Git("-C", path, "switch", "--quiet", "-c", "elsewhere")
			return path
		}, ""},
		{"a row renamed twice goes to its new name", func(r *rig) string {
			path := r.newBranch("topic").Path
			r.repo.Git("-C", path, "branch", "-m", "better")
			r.repo.Git("-C", path, "branch", "-m", "best")
			return path
		}, "best"},
	}
	for _, tc := range cases {
		t.Run(tc.name, tc.run)
	}
}

func TestTheWholeNameOfTheMainBranchIsRefused(t *testing.T) {
	r := newRig(t)
	r.mainIs("release/2.0")
	r.publish(9, "other")
	pull := r.pulls[9]
	pull.Branch = "release/2.0"
	r.pulls[9] = pull
	made := r.checkOut(`{"repository":"acme/api","number":9}`)
	r.edit(made.Path, "x")
	_, err := r.push(made.Path, "t")
	requireKind(t, err, problem.KindRefused)
}

func TestTheServerSaysWhichBranchIsMainWhenTheCopyDoesNot(t *testing.T) {
	r := newRig(t)
	r.repo.Git("push", "--quiet", "origin", "main:release/2.0")
	r.repo.Git("--git-dir="+r.origin, "symbolic-ref", "HEAD", "refs/heads/release/2.0")
	_, err := r.serve("new-branch", `{"repository":"acme/api","branch":"release/2.0"}`)
	requireKind(t, err, problem.KindInvalid)
}
