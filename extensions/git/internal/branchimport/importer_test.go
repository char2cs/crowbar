package branchimport_test

import (
	"errors"
	"path/filepath"
	"reflect"
	"slices"
	"strings"
	"testing"

	"github.com/char2cs/crowbar/extensions/git/internal/folder/owner"
	"github.com/char2cs/crowbar/extensions/git/internal/folder/record"
	"github.com/char2cs/crowbar/extensions/git/internal/forge/pull"
	"github.com/char2cs/crowbar/extensions/git/internal/guest/invocation"
	"github.com/char2cs/crowbar/extensions/git/internal/guest/problem"
	intake "github.com/char2cs/crowbar/extensions/git/internal/provision/intake"
)

const feature = "feat/x"

func TestImportCreatesTheWorktreeForThePendingThread(t *testing.T) {
	w := newWorld()
	key, err := w.service().Import(call(repoKey), intake.ImportRequest{Branch: feature})
	if err != nil {
		t.Fatalf("import: %v", err)
	}
	expect(t, "key", key, worktreeKey(feature))
	stored := w.get(key)
	expect(t, "phase", stored.Spec.State.Phase, record.PhaseReady)
	expect(t, "for-thread", deref(stored.Spec.ForThread), pending)
	expect(t, "parent", deref(stored.Spec.Parent), repoKey)
	expect(t, "path", deref(stored.Spec.Path), pathOf(feature))
	expect(t, "label", stored.Spec.Style.Label, feature)
	expectDeep(t, "creates", w.created, []created{{repo: repoPath, path: pathOf(feature), branch: feature}})
}

type refusalCase struct {
	name    string
	prepare func(*world)
	row     string
	pending string
	branch  string
	kind    problem.ErrorKind
}

func (c refusalCase) run(t *testing.T) {
	w := newWorld()
	if c.prepare != nil {
		c.prepare(w)
	}
	in := call(c.row)
	in.PendingThreadID = c.pending
	_, err := w.service().Import(in, intake.ImportRequest{Branch: c.branch})
	requireKind(t, err, c.kind)
	expect(t, "worktrees created", len(w.created), 0)
	expect(t, "operations started", len(w.started), 0)
}

func TestImportRefusesWhatCannotBeImported(t *testing.T) {
	cases := []refusalCase{
		{name: "the default branch", row: repoKey, pending: pending, branch: main, kind: problem.KindInvalid},
		{name: "a row outside any repository", row: "plain", pending: pending, branch: feature, kind: problem.KindInvalid},
		{name: "a held branch's row", row: heldKey, pending: pending, branch: feature, kind: problem.KindInvalid},
		{name: "no pending thread", row: repoKey, branch: feature, kind: problem.KindInvalid},
		{
			name:    "a branch another folder already holds",
			prepare: func(w *world) { w.place(feature, "repo:/work/app/wt:/elsewhere/x") },
			row:     repoKey,
			pending: pending,
			branch:  feature,
			kind:    problem.KindRefused,
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, tc.run)
	}
}

type infraCase struct {
	name    string
	prepare func(*world)
}

func (c infraCase) run(t *testing.T) {
	w := newWorld()
	c.prepare(w)
	_, err := w.service().Import(call(repoKey), intake.ImportRequest{Branch: feature})
	if err == nil {
		t.Fatal("import succeeded")
	}
}

func TestImportReportsInfrastructureErrors(t *testing.T) {
	cases := []infraCase{
		{name: "the folder list", prepare: func(w *world) { w.listErr = errBoom }},
		{name: "the path allocation", prepare: func(w *world) { w.allocateErr = errBoom }},
		{name: "the operation", prepare: func(w *world) { w.startErr = errBoom }},
		{name: "the busy upsert", prepare: func(w *world) { w.upsertFailAt = map[string]bool{"busy": true} }},
		{name: "the ready upsert", prepare: func(w *world) { w.upsertFailAt = map[string]bool{"ready": true} }},
	}
	for _, tc := range cases {
		t.Run(tc.name, tc.run)
	}
}

func TestImportIsIdempotentOnceReady(t *testing.T) {
	w := newWorld()
	first, err := w.service().Import(call(repoKey), intake.ImportRequest{Branch: feature})
	if err != nil {
		t.Fatalf("first: %v", err)
	}
	second, err := w.service().Import(call(repoKey), intake.ImportRequest{Branch: feature})
	if err != nil {
		t.Fatalf("second: %v", err)
	}
	expect(t, "second key", second, first)
	expect(t, "worktrees created", len(w.created), 1)
	expect(t, "operations started", len(w.started), 1)
}

func TestImportLocksWhenAsked(t *testing.T) {
	w := newWorld()
	key, err := w.service().Import(call(repoKey), intake.ImportRequest{Branch: feature, Lock: true})
	if err != nil {
		t.Fatalf("import: %v", err)
	}
	expect(t, "locks", len(w.locks), 1)
	expect(t, "locked owner", w.locks[0].Owner, key)
	expect(t, "locked folder", w.locks[0].ID, w.get(key).ID)
}

func TestImportLeavesTheBranchUnlockedByDefault(t *testing.T) {
	w := newWorld()
	if _, err := w.service().Import(call(repoKey), intake.ImportRequest{Branch: feature}); err != nil {
		t.Fatalf("import: %v", err)
	}
	expect(t, "locks", len(w.locks), 0)
}

func TestImportReturnsALockFailure(t *testing.T) {
	w := newWorld()
	w.lockErr = errBoom
	_, err := w.service().Import(call(repoKey), intake.ImportRequest{Branch: feature, Lock: true})
	if err == nil {
		t.Fatal("import succeeded")
	}
	expect(t, "offers", len(w.offered), 1)
}

type nestCase struct {
	name       string
	links      []pull.PRLink
	seeded     map[string]string
	branch     string
	wantParent map[string]string
	wantMinted []string
}

func (c nestCase) run(t *testing.T) {
	w := newWorld()
	w.links = c.links
	for branch, key := range c.seeded {
		w.place(branch, key)
	}
	if _, err := w.service().Import(call(repoKey), intake.ImportRequest{Branch: c.branch}); err != nil {
		t.Fatalf("import: %v", err)
	}
	for branch, parent := range c.wantParent {
		expect(t, "parent of "+branch, deref(w.get(worktreeKey(branch)).Spec.Parent), parent)
	}
	assertMinted(t, w, c.wantMinted)
}

func assertMinted(
	t *testing.T,
	w *world,
	wantKeys []string,
) {
	t.Helper()
	var wantThreads []string
	for _, key := range wantKeys {
		wantThreads = append(wantThreads, space+":"+key)
		minted := deref(w.get(key).Spec.ForThread)
		expect(t, "base owns a minted thread", minted != "" && minted != pending, true)
	}
	expect(t, "threads", slices.Equal(w.threads, wantThreads), true)
}

func TestImportNestsUnderTheOpenPullRequestBases(t *testing.T) {
	cases := []nestCase{
		{
			name:       "no pull request",
			branch:     "feat/b",
			wantParent: map[string]string{"feat/b": repoKey},
		},
		{
			name:       "base is the default branch",
			links:      []pull.PRLink{{Head: "feat/b", Base: main}},
			branch:     "feat/b",
			wantParent: map[string]string{"feat/b": repoKey},
		},
		{
			name:       "base is not imported yet",
			links:      []pull.PRLink{{Head: "feat/b", Base: "feat/a"}, {Head: "feat/a", Base: main}},
			branch:     "feat/b",
			wantParent: map[string]string{"feat/b": worktreeKey("feat/a"), "feat/a": repoKey},
			wantMinted: []string{worktreeKey("feat/a")},
		},
		{
			name:       "base is already imported",
			links:      []pull.PRLink{{Head: "feat/b", Base: "feat/a"}},
			seeded:     map[string]string{"feat/a": "repo:/work/app/wt:/elsewhere/a"},
			branch:     "feat/b",
			wantParent: map[string]string{"feat/b": "repo:/work/app/wt:/elsewhere/a"},
		},
		{
			name: "two bases are created root first",
			links: []pull.PRLink{
				{Head: "feat/c", Base: "feat/b"},
				{Head: "feat/b", Base: "feat/a"},
				{Head: "feat/a", Base: main},
			},
			branch: "feat/c",
			wantParent: map[string]string{
				"feat/c": worktreeKey("feat/b"),
				"feat/b": worktreeKey("feat/a"),
				"feat/a": repoKey,
			},
			wantMinted: []string{worktreeKey("feat/a"), worktreeKey("feat/b")},
		},
		{
			name:       "a cycle of bases stops at the first repeat",
			links:      []pull.PRLink{{Head: "feat/a", Base: "feat/b"}, {Head: "feat/b", Base: "feat/a"}},
			branch:     "feat/a",
			wantParent: map[string]string{"feat/a": worktreeKey("feat/b"), "feat/b": repoKey},
			wantMinted: []string{worktreeKey("feat/b")},
		},
		{
			name:       "a pull request without a base is ignored",
			links:      []pull.PRLink{{Head: "feat/b"}},
			branch:     "feat/b",
			wantParent: map[string]string{"feat/b": repoKey},
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, tc.run)
	}
}

func TestImportKeepsGoingWhenABaseFails(t *testing.T) {
	w := newWorld()
	w.links = []pull.PRLink{{Head: "feat/b", Base: "feat/a"}}
	w.createErr["feat/a"] = errBoom
	if _, err := w.service().Import(call(repoKey), intake.ImportRequest{Branch: "feat/b"}); err != nil {
		t.Fatalf("import: %v", err)
	}
	base := w.get(worktreeKey("feat/a"))
	expect(t, "base phase", string(base.Spec.State.Phase), "failed")
	expect(t, "base owns a thread", deref(base.Spec.ForThread) != "", true)
	expect(t, "branch parent", deref(w.get(worktreeKey("feat/b")).Spec.Parent), base.Spec.Key)
}

func TestImportSkipsABaseWhoseThreadCannotBeMade(t *testing.T) {
	w := newWorld()
	w.links = []pull.PRLink{{Head: "feat/b", Base: "feat/a"}}
	w.threadErr = errBoom
	if _, err := w.service().Import(call(repoKey), intake.ImportRequest{Branch: "feat/b"}); err != nil {
		t.Fatalf("import: %v", err)
	}
	expect(t, "base thread", deref(w.get(worktreeKey("feat/a")).Spec.ForThread), "")
	expect(t, "warned", len(w.warnings) > 0, true)
}

func TestImportSkipsABaseWhosePathCannotBeAllocated(t *testing.T) {
	w := newWorld()
	w.links = []pull.PRLink{{Head: "feat/b", Base: "feat/a"}}
	w.allocateFailFor = "feat-a"
	if _, err := w.service().Import(call(repoKey), intake.ImportRequest{Branch: "feat/b"}); err != nil {
		t.Fatalf("import: %v", err)
	}
	expect(t, "base folder", w.get(worktreeKey("feat/a")).ID, "")
	expect(t, "branch parent", deref(w.get(worktreeKey("feat/b")).Spec.Parent), repoKey)
}

func TestTheRosterCountsWorktreesAndHeldBranchesButNotTheRepoOrOtherRepos(t *testing.T) {
	w := newWorld()
	w.remote = []string{"feat/wt", "feat/held", "feat/other", "feat/free"}
	w.place("feat/wt", "repo:/work/app/wt:/elsewhere/wt")
	w.place("ignored label", "repo:/work/app/branch:feat/held")
	w.place("feat/other", "repo:/work/lib/wt:/elsewhere/other")
	w.place("feat/free", owner.RepoKey(repoPath))
	choices := choicesOf(t, w, repoKey)
	enabled := map[string]bool{}
	for _, entry := range choices {
		enabled[entry.Value] = entry.Enabled
	}
	expect(t, "worktree is taken", enabled["feat/wt"], false)
	expect(t, "held branch is taken", enabled["feat/held"], false)
	expect(t, "other repository's branch is free", enabled["feat/other"], true)
	expect(t, "repo row's label is not a branch", enabled["feat/free"], true)
}

const (
	space     = "space-1"
	spaceRoot = "/work"
	repoPath  = "/work/app"
	repoKey   = "repo:/work/app"
	pending   = "thread-pending"
	main      = "main"
)

var errBoom = errors.New("boom")

func call(branchRow string) invocation.Call {
	return invocation.Call{SpaceID: space, SpaceRoot: spaceRoot, FolderKey: branchRow, PendingThreadID: pending}
}

func deref(value *string) string {
	if value == nil {
		return ""
	}
	return *value
}

func pathOf(branch string) string {
	return filepath.Join(spaceRoot, ".spaces", strings.ReplaceAll(branch, "/", "-")+".1")
}

func worktreeKey(branch string) string {
	return owner.WorktreeKey(repoPath, pathOf(branch))
}

func TestNewReturnsAServiceOverItsDeps(t *testing.T) {
	if newWorld().service() == nil {
		t.Fatal("service is nil")
	}
}

func expect[T comparable](
	t *testing.T,
	what string,
	got T,
	want T,
) {
	t.Helper()
	if got != want {
		t.Fatalf("%s = %v, want %v", what, got, want)
	}
}

func expectDeep(
	t *testing.T,
	what string,
	got any,
	want any,
) {
	t.Helper()
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("%s = %+v, want %+v", what, got, want)
	}
}

func requireKind(
	t *testing.T,
	err error,
	kind problem.ErrorKind,
) (message string) {
	t.Helper()
	var failure problem.Error
	if !errors.As(err, &failure) {
		t.Fatalf("err = %v, want a %s error", err, kind)
	}
	expect(t, "error kind", failure.Kind, kind)
	return failure.Message
}
