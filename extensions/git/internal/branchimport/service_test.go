package branchimport_test

import (
	"errors"
	"fmt"
	"path/filepath"
	"reflect"
	"slices"
	"strings"
	"testing"

	"github.com/char2cs/crowbar/extensions/git/internal/branchimport"
	"github.com/char2cs/crowbar/extensions/git/internal/branchimport/work"
	"github.com/char2cs/crowbar/extensions/git/internal/folder/owner"
	"github.com/char2cs/crowbar/extensions/git/internal/folder/record"
	"github.com/char2cs/crowbar/extensions/git/internal/folder/store"
	"github.com/char2cs/crowbar/extensions/git/internal/forge"
	"github.com/char2cs/crowbar/extensions/git/internal/guest"
	"github.com/char2cs/crowbar/extensions/git/internal/lock"
	"github.com/char2cs/crowbar/extensions/git/internal/provision"
	"github.com/char2cs/crowbar/extensions/git/internal/worktree"
)

const (
	space     = "space-1"
	spaceRoot = "/work"
	repoPath  = "/work/app"
	repoKey   = "repo:/work/app"
	pending   = "thread-pending"
	main      = "main"
)

var errBoom = errors.New("boom")

type started struct {
	kind   string
	label  string
	folder string
	thread string
}

type created struct {
	repo   string
	path   string
	branch string
}

type world struct {
	folders         map[string]store.Stored
	issued          int
	order           []string
	threads         []string
	started         []started
	states          []string
	succeeded       int
	failed          []string
	created         []created
	existing        []created
	createErr       map[string]error
	existingErr     error
	holders         map[string]worktree.Holder
	tips            map[string]string
	tipErr          error
	detached        []string
	detachErr       error
	remote          []string
	remoteErr       error
	protected       []string
	links           []forge.PRLink
	defaultName     string
	locks           []lock.Folder
	lockErr         error
	actions         map[string][]lock.ActionState
	warnings        []string
	allocated       []string
	threadErr       error
	startErr        error
	listErr         error
	upsertFailAt    map[string]bool
	allocateErr     error
	allocateFailFor string
}

func newWorld() *world {
	return &world{
		folders:     map[string]store.Stored{repoKey: {ID: "id-repo", Rev: 1, Spec: record.Spec{Key: repoKey}}},
		createErr:   map[string]error{},
		holders:     map[string]worktree.Holder{},
		tips:        map[string]string{},
		actions:     map[string][]lock.ActionState{},
		defaultName: main,
	}
}

func (w *world) service() *branchimport.Service {
	return branchimport.New(branchimport.Deps{
		Listing:    w,
		Upserts:    w,
		Allocator:  w,
		Threads:    w,
		Operations: w,
		Checkouts:  checkouts{world: w},
		Holders:    w,
		Tips:       w,
		Detacher:   w,
		Remotes:    w,
		Forge:      w,
		Defaults:   w,
		Locks:      w,
		Actions:    w,
		Logger:     w,
	})
}

func (w *world) List(_ string) (
	listed []store.Stored,
	err error,
) {
	if w.listErr != nil {
		return nil, w.listErr
	}
	for _, stored := range w.folders {
		listed = append(listed, stored)
	}
	return listed, nil
}

func (w *world) Upsert(
	_ string,
	spec record.Spec,
	rev uint64,
) (
	stored store.Stored,
	err error,
) {
	current, found := w.folders[spec.Key]
	if rev != 0 && rev != current.Rev {
		return store.Stored{}, fmt.Errorf("stale revision %d for %s", rev, spec.Key)
	}
	if w.upsertFailAt[string(spec.State.Phase)] {
		return store.Stored{}, errBoom
	}
	if !found {
		w.issued++
		current.ID = fmt.Sprintf("id-%d", w.issued)
	}
	current.Rev++
	current.Spec = spec
	w.folders[spec.Key] = current
	w.order = append(w.order, spec.Key+"="+string(spec.State.Phase))
	return current, nil
}

func (w *world) AllocatePath(
	_ string,
	hint string,
) (
	path string,
	err error,
) {
	if w.allocateErr != nil || hint == w.allocateFailFor {
		return "", errBoom
	}
	path = filepath.Join(spaceRoot, ".spaces", hint+".1")
	w.allocated = append(w.allocated, path)
	return path, nil
}

func (w *world) Create(
	spaceID string,
	folderKey string,
) (
	id string,
	err error,
) {
	if w.threadErr != nil {
		return "", w.threadErr
	}
	w.threads = append(w.threads, spaceID+":"+folderKey)
	return fmt.Sprintf("thread-%d", len(w.threads)), nil
}

func (w *world) Start(
	kind string,
	label string,
	folderKey *string,
	thread *string,
) (
	operation work.Operation,
	err error,
) {
	if w.startErr != nil {
		return nil, w.startErr
	}
	w.started = append(w.started, started{kind: kind, label: label, folder: deref(folderKey), thread: deref(thread)})
	return operationView{world: w}, nil
}

type operationView struct {
	world *world
}

func (o operationView) SaveState(state string) {
	o.world.states = append(o.world.states, state)
}

func (o operationView) Succeed() error {
	o.world.succeeded++
	return nil
}

func (o operationView) Fail(reason string) error {
	o.world.failed = append(o.world.failed, reason)
	return nil
}

func (w *world) Lock(locked lock.Folder) error {
	if w.lockErr != nil {
		return w.lockErr
	}
	w.locks = append(w.locks, locked)
	return nil
}

func (w *world) Get(folderID string) []lock.ActionState {
	return w.actions[folderID]
}

func (w *world) Set(
	folderID string,
	items []lock.ActionState,
) error {
	w.actions[folderID] = items
	return nil
}

func (w *world) pushed(folderKey string) (ids []string) {
	for _, state := range w.actions[w.folders[folderKey].ID] {
		ids = append(ids, state.ID)
	}
	return ids
}

type checkouts struct {
	world *world
}

func (c checkouts) Create(
	repo string,
	path string,
	branch string,
	_ worktree.Parent,
) (
	added worktree.Added,
	err error,
) {
	if err = c.world.createErr[branch]; err != nil {
		return worktree.Added{}, err
	}
	c.world.created = append(c.world.created, created{repo: repo, path: path, branch: branch})
	return worktree.Added{}, nil
}

func (c checkouts) AddExisting(
	repo string,
	path string,
	branch string,
) (
	added worktree.Added,
	err error,
) {
	if c.world.existingErr != nil {
		return worktree.Added{}, c.world.existingErr
	}
	c.world.existing = append(c.world.existing, created{repo: repo, path: path, branch: branch})
	return worktree.Added{}, nil
}

func (w *world) ResolveHolder(
	_ string,
	branch string,
) (
	holder worktree.Holder,
	err error,
) {
	return w.holders[branch], nil
}

func (w *world) LocalTip(
	_ string,
	branch string,
) (
	sha string,
	err error,
) {
	return w.tips[branch], w.tipErr
}

func (w *world) Detach(dir string) error {
	if w.detachErr != nil {
		return w.detachErr
	}
	w.detached = append(w.detached, dir)
	return nil
}

func (w *world) RemoteBranches(
	_ string,
	protected []string,
	imported []string,
) (
	branches []worktree.RemoteBranch,
	err error,
) {
	if w.remoteErr != nil {
		return nil, w.remoteErr
	}
	for _, name := range w.remote {
		branches = append(branches, worktree.RemoteBranch{
			Name:      name,
			Protected: slices.Contains(protected, name),
			Imported:  slices.Contains(imported, name),
		})
	}
	return branches, nil
}

func (w *world) ProtectedBranches(_ string) []string {
	return w.protected
}

func (w *world) OpenPullRequests(_ string) []forge.PRLink {
	return w.links
}

func (w *world) DefaultBranch(_ string) string {
	return w.defaultName
}

func (w *world) Warn(message string) {
	w.warnings = append(w.warnings, message)
}

func (w *world) place(
	branch string,
	key string,
) {
	w.issued++
	w.folders[key] = store.Stored{
		ID:   fmt.Sprintf("id-seed-%d", w.issued),
		Rev:  1,
		Spec: record.Spec{Key: key, Style: record.Style{Label: branch}},
	}
}

func (w *world) get(key string) store.Stored {
	return w.folders[key]
}

func call(branchRow string) guest.Call {
	return guest.Call{SpaceID: space, SpaceRoot: spaceRoot, FolderKey: branchRow, PendingThreadID: pending}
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
	kind guest.ErrorKind,
) (message string) {
	t.Helper()
	var failure guest.Error
	if !errors.As(err, &failure) {
		t.Fatalf("err = %v, want a %s error", err, kind)
	}
	expect(t, "error kind", failure.Kind, kind)
	return failure.Message
}

type failureCase struct {
	name        string
	cause       error
	holder      worktree.Holder
	wantReason  string
	wantActions []string
	wantKind    guest.ErrorKind
}

func (c failureCase) run(t *testing.T) {
	w := newWorld()
	w.createErr[feature] = c.cause
	w.holders[feature] = c.holder
	key := worktreeKey(feature)
	_, err := w.service().Import(call(repoKey), provision.ImportRequest{Branch: feature})
	requireKind(t, err, c.wantKind)
	stored := w.get(key)
	expect(t, "phase", stored.Spec.State.Phase, record.PhaseFailed)
	expect(t, "reason", stored.Spec.State.Detail, c.wantReason)
	expectDeep(t, "pushed actions", w.pushed(key), c.wantActions)
	expectDeep(t, "operation failures", w.failed, []string{c.wantReason})
}

func TestImportFailureShapesTheRow(t *testing.T) {
	cases := []failureCase{
		{
			name:        "an unexplained failure offers retry",
			cause:       errBoom,
			wantReason:  "boom",
			wantActions: []string{"git.retry"},
			wantKind:    guest.KindFailed,
		},
		{
			name:        "a branch that exists",
			cause:       &worktree.BranchExistsError{Branch: feature, Cause: errBoom},
			wantReason:  "branch feat/x already exists",
			wantActions: []string{"git.retry"},
			wantKind:    guest.KindFailed,
		},
		{
			name:        "a missing grant",
			cause:       guest.NeedsApproval("process:git"),
			wantReason:  "needs approval",
			wantActions: []string{"git.retry"},
			wantKind:    guest.KindNeedsApproval,
		},
		{
			name:        "held by a checkout inside the Space",
			cause:       errBoom,
			holder:      worktree.Holder{Kind: worktree.HeldByExternal, Path: "/work/other"},
			wantReason:  "branch feat/x is checked out at /work/other",
			wantActions: []string{"git.detach"},
			wantKind:    guest.KindFailed,
		},
		{
			name:        "held by the main checkout",
			cause:       errBoom,
			holder:      worktree.Holder{Kind: worktree.HeldByHome, Path: repoPath},
			wantReason:  "branch feat/x is checked out at /work/app",
			wantActions: []string{"git.detach"},
			wantKind:    guest.KindFailed,
		},
		{
			name:       "held by a checkout outside the Space",
			cause:      errBoom,
			holder:     worktree.Holder{Kind: worktree.HeldByExternal, Path: "/home/u/other"},
			wantReason: "held outside this Space",
			wantKind:   guest.KindFailed,
		},
		{
			name:        "held by another Crowbar workspace",
			cause:       errBoom,
			holder:      worktree.Holder{Kind: worktree.HeldByManaged, Path: "/home/u/.crowbar/spaces/x"},
			wantReason:  "branch is checked out in another Crowbar workspace",
			wantActions: []string{"git.retry"},
			wantKind:    guest.KindFailed,
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, tc.run)
	}
}

func TestImportRetryClearsTheRepairActions(t *testing.T) {
	w := newWorld()
	w.createErr[feature] = errBoom
	key := worktreeKey(feature)
	if _, err := w.service().Import(call(repoKey), provision.ImportRequest{Branch: feature}); err == nil {
		t.Fatal("first import succeeded")
	}
	delete(w.createErr, feature)
	if _, err := w.service().Import(call(repoKey), provision.ImportRequest{Branch: feature}); err != nil {
		t.Fatalf("retry: %v", err)
	}
	expect(t, "pushed actions", len(w.pushed(key)), 0)
	expect(t, "phase", w.get(key).Spec.State.Phase, record.PhaseReady)
}

func TestImportLocksAFailedHeldBranch(t *testing.T) {
	w := newWorld()
	w.createErr[feature] = errBoom
	w.holders[feature] = worktree.Holder{Kind: worktree.HeldByExternal, Path: "/home/u/other"}
	_, err := w.service().Import(call(repoKey), provision.ImportRequest{Branch: feature, Lock: true})
	requireKind(t, err, guest.KindFailed)
	expect(t, "locks", len(w.locks), 1)
	expect(t, "locked owner", w.locks[0].Owner, worktreeKey(feature))
}

func TestImportKeepsTheFailureWhenTheFailedRowCannotBeSaved(t *testing.T) {
	w := newWorld()
	w.createErr[feature] = errBoom
	w.upsertFailAt = map[string]bool{"failed": true}
	_, err := w.service().Import(call(repoKey), provision.ImportRequest{Branch: feature})
	requireKind(t, err, guest.KindFailed)
	expect(t, "warnings", len(w.warnings) > 0, true)
}

type nestCase struct {
	name       string
	links      []forge.PRLink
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
	if _, err := w.service().Import(call(repoKey), provision.ImportRequest{Branch: c.branch}); err != nil {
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
			links:      []forge.PRLink{{Head: "feat/b", Base: main}},
			branch:     "feat/b",
			wantParent: map[string]string{"feat/b": repoKey},
		},
		{
			name:       "base is not imported yet",
			links:      []forge.PRLink{{Head: "feat/b", Base: "feat/a"}, {Head: "feat/a", Base: main}},
			branch:     "feat/b",
			wantParent: map[string]string{"feat/b": worktreeKey("feat/a"), "feat/a": repoKey},
			wantMinted: []string{worktreeKey("feat/a")},
		},
		{
			name:       "base is already imported",
			links:      []forge.PRLink{{Head: "feat/b", Base: "feat/a"}},
			seeded:     map[string]string{"feat/a": "repo:/work/app/wt:/elsewhere/a"},
			branch:     "feat/b",
			wantParent: map[string]string{"feat/b": "repo:/work/app/wt:/elsewhere/a"},
		},
		{
			name: "two bases are created root first",
			links: []forge.PRLink{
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
			links:      []forge.PRLink{{Head: "feat/a", Base: "feat/b"}, {Head: "feat/b", Base: "feat/a"}},
			branch:     "feat/a",
			wantParent: map[string]string{"feat/a": worktreeKey("feat/b"), "feat/b": repoKey},
			wantMinted: []string{worktreeKey("feat/b")},
		},
		{
			name:       "a pull request without a base is ignored",
			links:      []forge.PRLink{{Head: "feat/b"}},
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
	w.links = []forge.PRLink{{Head: "feat/b", Base: "feat/a"}}
	w.createErr["feat/a"] = errBoom
	if _, err := w.service().Import(call(repoKey), provision.ImportRequest{Branch: "feat/b"}); err != nil {
		t.Fatalf("import: %v", err)
	}
	base := w.get(worktreeKey("feat/a"))
	expect(t, "base phase", string(base.Spec.State.Phase), "failed")
	expect(t, "base owns a thread", deref(base.Spec.ForThread) != "", true)
	expectDeep(t, "base actions", w.pushed(base.Spec.Key), []string{"git.retry"})
	expect(t, "branch parent", deref(w.get(worktreeKey("feat/b")).Spec.Parent), base.Spec.Key)
}

func TestImportSkipsABaseWhoseThreadCannotBeMade(t *testing.T) {
	w := newWorld()
	w.links = []forge.PRLink{{Head: "feat/b", Base: "feat/a"}}
	w.threadErr = errBoom
	if _, err := w.service().Import(call(repoKey), provision.ImportRequest{Branch: "feat/b"}); err != nil {
		t.Fatalf("import: %v", err)
	}
	expect(t, "base thread", deref(w.get(worktreeKey("feat/a")).Spec.ForThread), "")
	expect(t, "warned", len(w.warnings) > 0, true)
}

func TestImportSkipsABaseWhosePathCannotBeAllocated(t *testing.T) {
	w := newWorld()
	w.links = []forge.PRLink{{Head: "feat/b", Base: "feat/a"}}
	w.allocateFailFor = "feat-a"
	if _, err := w.service().Import(call(repoKey), provision.ImportRequest{Branch: "feat/b"}); err != nil {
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
