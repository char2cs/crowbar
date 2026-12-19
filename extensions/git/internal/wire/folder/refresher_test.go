package folder_test

import (
	"errors"
	"reflect"
	"testing"

	"github.com/char2cs/crowbar/extensions/git/internal/decorate/checkout"
	"github.com/char2cs/crowbar/extensions/git/internal/decorate/mark"
	"github.com/char2cs/crowbar/extensions/git/internal/folder/owner"
	"github.com/char2cs/crowbar/extensions/git/internal/folder/record"
	"github.com/char2cs/crowbar/extensions/git/internal/folder/store"
	"github.com/char2cs/crowbar/extensions/git/internal/forge/pull"
	domainspec "github.com/char2cs/crowbar/extensions/git/internal/host/folder/spec"
	"github.com/char2cs/crowbar/extensions/git/internal/host/folder/style"
	domainstate "github.com/char2cs/crowbar/extensions/git/internal/host/thread/state"
	domainlisting "github.com/char2cs/crowbar/extensions/git/internal/ignore/listing"
	"github.com/char2cs/crowbar/extensions/git/internal/lock/scope"
	"github.com/char2cs/crowbar/extensions/git/internal/lock/site"
	"github.com/char2cs/crowbar/extensions/git/internal/status"
	wire "github.com/char2cs/crowbar/extensions/git/internal/wire/folder"
	"github.com/char2cs/crowbar/extensions/git/internal/wire/folder/internal/refresh"
	"github.com/char2cs/crowbar/extensions/git/internal/worktree"
)

const (
	repoRoot = "/r"
	treePath = "/w"
	repoKey  = "repo:/r"
	treeKey  = "repo:/r/wt:/w"
	spaceID  = "space"
)

type recorder struct {
	calls    []string
	snapshot status.Snapshot
	threads  map[string][]domainstate.Thread
	pull     *pull.PRInfo
	checkout checkout.Checkout
	listed   []string
	ignored  domainlisting.Checkout
	locked   site.Folder
	bases    []string
	failures map[string]error
}

func (r *recorder) Read(
	dir string,
	base string,
) (
	snap status.Snapshot,
	err error,
) {
	r.calls = append(r.calls, "status")
	r.bases = append(r.bases, base)
	return r.snapshot, r.failures["status"]
}

func (r *recorder) Refresh(
	checkout checkout.Checkout,
	threads []string,
) error {
	r.calls = append(r.calls, "decorate")
	r.checkout, r.listed = checkout, threads
	return r.failures["decorate"]
}

func (r *recorder) Sync(
	space string,
	checkout domainlisting.Checkout,
) error {
	r.calls = append(r.calls, "ignore")
	r.ignored = checkout
	return r.failures["ignore"]
}

func (r *recorder) SyncUnprotected(folder site.Folder) error {
	r.calls = append(r.calls, "lock")
	r.locked = folder
	return r.failures["lock"]
}

func (r *recorder) List(folder string) (
	listed []domainstate.Thread,
	err error,
) {
	return r.threads[folder], r.failures["threads"]
}

func (r *recorder) PollOnView(
	cwd string,
	branch string,
) (
	state pull.State,
	err error,
) {
	return pull.State{PR: r.pull}, r.failures["pull"]
}

func (r *recorder) refresher(
	source *folders,
	entries []worktree.Entry,
) wire.Refresher {
	return wire.NewRefresher(refresh.Refreshing{
		Index:       source,
		Lister:      lister{entries: entries},
		Statuses:    r,
		Decorations: r,
		Ignores:     r,
		Locks:       r,
		Threads:     r,
		Pulls:       r,
	})
}

func hostFolder(
	id string,
	key string,
	path string,
	label string,
) domainspec.Folder {
	spec := domainspec.Spec{SpaceID: spaceID, Key: key, Style: style.Style{Icon: "icon-" + label, Label: label}}
	if path != "" {
		spec.Path = pointerTo(path)
	}
	return domainspec.Folder{ID: id, Spec: spec}
}

func storedTree() store.Stored {
	return store.Stored{ID: "f2", Spec: record.Spec{Key: treeKey, Parent: pointerTo(repoKey), Path: pointerTo(treePath)}}
}

func TestRefresherRunsDecorationsIgnoresAndLockInOrder(t *testing.T) {
	source := &folders{listed: []domainspec.Folder{
		hostFolder("f1", repoKey, repoRoot, "crowbar"),
		hostFolder("f2", treeKey, treePath, "feat"),
	}}
	run := &recorder{
		snapshot: status.Snapshot{
			Branch:    "feat",
			Added:     3,
			Deleted:   1,
			Entries:   []status.Entry{{Path: "a.go", Kind: status.KindModified}, {Path: "b.go", Kind: status.KindModified}},
			Conflicts: []string{"b.go"},
		},
		threads: map[string][]domainstate.Thread{treeKey: {{ID: "t1"}, {ID: "t2"}}},
	}
	entries := []worktree.Entry{{Path: repoRoot, Branch: "main"}, {Path: treePath, Branch: "feat"}}
	if err := run.refresher(source, entries).Refresh(spaceID, storedTree()); err != nil {
		t.Fatalf("refresh: %v", err)
	}
	if want := []string{"status", "decorate", "ignore", "lock"}; !reflect.DeepEqual(run.calls, want) {
		t.Fatalf("calls = %v, want %v", run.calls, want)
	}
	wantCheckout := checkout.Checkout{
		Space:   spaceID,
		Folder:  "f2",
		Path:    treePath,
		Place:   checkout.Place{Repo: "crowbar", RepoIcon: "icon-crowbar", Parent: "main", Branch: "feat"},
		Added:   3,
		Deleted: 1,
		Entries: []mark.Entry{{Path: "a.go", Kind: mark.KindModified}, {Path: "b.go", Kind: mark.KindModified, Conflicted: true}},
	}
	sameThreads := reflect.DeepEqual(run.listed, []string{"t1", "t2"})
	sameCheckout := reflect.DeepEqual(run.checkout, wantCheckout) && sameThreads
	if !sameCheckout || run.bases[0] != "main" {
		t.Fatalf("checkout = %+v threads = %v bases = %v", run.checkout, run.listed, run.bases)
	}
	wantIgnore := domainlisting.Checkout{Key: treeKey, Root: treePath, Kind: domainlisting.KindWorktree, BadgeKey: repoKey}
	wantLock := site.Folder{ID: "f2", Owner: treeKey, Kind: scope.KindWorktree}
	if run.ignored != wantIgnore || run.locked != wantLock {
		t.Fatalf("ignored = %+v locked = %+v", run.ignored, run.locked)
	}
}

type parentCase struct {
	name     string
	stored   store.Stored
	listed   []domainspec.Folder
	wantBase string
	wantKind domainlisting.Kind
	ignores  bool
}

func (tc parentCase) run(t *testing.T) {
	run := &recorder{}
	if err := run.refresher(&folders{listed: tc.listed}, nil).Refresh(spaceID, tc.stored); err != nil {
		t.Fatalf("refresh: %v", err)
	}
	synced := run.ignored != domainlisting.Checkout{}
	kindMatches := !synced || run.ignored.Kind == tc.wantKind
	placed := run.bases[0] == tc.wantBase && synced == tc.ignores
	if !placed || !kindMatches {
		t.Fatalf("base = %q ignored = %+v", run.bases[0], run.ignored)
	}
}

func TestRefresherTreatsRepoAndPlaceholderParents(t *testing.T) {
	placeholderKey := owner.BranchKey(repoRoot, "dev")
	cases := []parentCase{
		{
			name:     "repo without parent",
			stored:   store.Stored{ID: "f1", Spec: record.Spec{Key: repoKey, Path: pointerTo(repoRoot)}},
			listed:   []domainspec.Folder{hostFolder("f1", repoKey, repoRoot, "crowbar")},
			wantKind: domainlisting.KindRepo,
			ignores:  true,
		},
		{
			name:     "placeholder parent",
			stored:   store.Stored{ID: "f2", Spec: record.Spec{Key: treeKey, Parent: &placeholderKey, Path: pointerTo(treePath)}},
			listed:   []domainspec.Folder{hostFolder("f3", placeholderKey, "", "dev")},
			wantBase: "dev",
			wantKind: domainlisting.KindWorktree,
			ignores:  true,
		},
		{
			name:   "placeholder is not synced for ignores",
			stored: store.Stored{ID: "f3", Spec: record.Spec{Key: placeholderKey, Path: pointerTo(repoRoot)}},
			listed: []domainspec.Folder{hostFolder("f3", placeholderKey, repoRoot, "dev")},
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, tc.run)
	}
}

type skipCase struct {
	name   string
	stored store.Stored
}

func (tc skipCase) run(t *testing.T) {
	run := &recorder{}
	if err := run.refresher(&folders{}, nil).Refresh(spaceID, tc.stored); err != nil || len(run.calls) != 0 {
		t.Fatalf("err = %v calls = %v", err, run.calls)
	}
}

func TestRefresherSkipsFoldersItDoesNotOwnOrWithoutPath(t *testing.T) {
	cases := []skipCase{
		{"user folder", store.Stored{Spec: record.Spec{Key: "notes", Path: pointerTo("/n")}}},
		{"no path", store.Stored{Spec: record.Spec{Key: treeKey}}},
		{"empty path", store.Stored{Spec: record.Spec{Key: treeKey, Path: pointerTo("")}}},
	}
	for _, tc := range cases {
		t.Run(tc.name, tc.run)
	}
}

func TestRefresherKeepsGoingAndJoinsEveryFailure(t *testing.T) {
	statusFail, ignoreFail, lockFail := errors.New("status"), errors.New("ignore"), errors.New("lock")
	run := &recorder{failures: map[string]error{"status": statusFail, "ignore": ignoreFail, "lock": lockFail}}
	source := &folders{listed: []domainspec.Folder{hostFolder("f1", repoKey, repoRoot, "crowbar")}}
	err := run.refresher(source, nil).Refresh(spaceID, storedTree())
	for _, want := range []error{statusFail, ignoreFail, lockFail} {
		if !errors.Is(err, want) {
			t.Fatalf("err = %v, missing %v", err, want)
		}
	}
	if want := []string{"status", "ignore", "lock"}; !reflect.DeepEqual(run.calls, want) {
		t.Fatalf("calls = %v, want %v", run.calls, want)
	}
}

type failureCase struct {
	name     string
	source   *folders
	failures map[string]error
	decorate bool
}

func (tc failureCase) run(t *testing.T) {
	run := &recorder{failures: tc.failures}
	err := run.refresher(tc.source, nil).Refresh(spaceID, storedTree())
	ran := reflect.DeepEqual(run.calls[:2], []string{"status", "decorate"})
	if !errors.Is(err, errBoom) || ran != tc.decorate {
		t.Fatalf("err = %v calls = %v", err, run.calls)
	}
}

var errBoom = errors.New("boom")

func TestRefresherReportsListingAndThreadFailures(t *testing.T) {
	cases := []failureCase{
		{"listing", &folders{failure: errBoom}, nil, false},
		{"threads", &folders{}, map[string]error{"threads": errBoom}, false},
		{"decoration", &folders{}, map[string]error{"decorate": errBoom}, true},
	}
	for _, tc := range cases {
		t.Run(tc.name, tc.run)
	}
}

type pullCase struct {
	name    string
	pull    *pull.PRInfo
	failure error
	branch  string
	want    checkout.Pull
}

func (tc pullCase) run(t *testing.T) {
	run := &recorder{
		snapshot: status.Snapshot{Branch: tc.branch},
		pull:     tc.pull,
		failures: map[string]error{"pull": tc.failure},
	}
	source := &folders{listed: []domainspec.Folder{hostFolder("f1", repoKey, repoRoot, "crowbar")}}
	if err := run.refresher(source, nil).Refresh(spaceID, storedTree()); err != nil {
		t.Fatalf("refresh: %v", err)
	}
	if run.checkout.Pull != tc.want {
		t.Fatalf("pull = %q, want %q", run.checkout.Pull, tc.want)
	}
}

func TestRefresherCarriesThePullRequestStateIntoTheCheckout(t *testing.T) {
	cases := []pullCase{
		{name: "open", pull: &pull.PRInfo{Status: "open"}, branch: "feat", want: checkout.PullOpen},
		{name: "merged", pull: &pull.PRInfo{Status: "merged"}, branch: "feat", want: checkout.PullMerged},
		{name: "closed", pull: &pull.PRInfo{Status: "closed"}, branch: "feat", want: checkout.PullClosed},
		{name: "unknown status", pull: &pull.PRInfo{Status: "draft"}, branch: "feat", want: checkout.PullNone},
		{name: "no pull request", branch: "feat", want: checkout.PullNone},
		{name: "lookup failure", failure: errBoom, branch: "feat", want: checkout.PullNone},
		{name: "detached head", pull: &pull.PRInfo{Status: "open"}, want: checkout.PullNone},
	}
	for _, tc := range cases {
		t.Run(tc.name, tc.run)
	}
}

func TestRefresherDecoratesThreadsOfUserFoldersNestedUnderTheOwnedFolder(t *testing.T) {
	notes := hostFolder("f3", "notes", "", "notes")
	notes.Spec.Parent = pointerTo(treeKey)
	deeper := hostFolder("f4", "deeper", "", "deeper")
	deeper.Spec.Parent = pointerTo("notes")
	other := hostFolder("f5", owner.BranchKey(repoRoot, "dev"), "", "dev")
	other.Spec.Parent = pointerTo(treeKey)
	nestedUnderOther := hostFolder("f6", "elsewhere", "", "elsewhere")
	nestedUnderOther.Spec.Parent = pointerTo(other.Spec.Key)
	source := &folders{listed: []domainspec.Folder{
		hostFolder("f1", repoKey, repoRoot, "crowbar"),
		hostFolder("f2", treeKey, treePath, "feat"),
		notes,
		deeper,
		other,
		nestedUnderOther,
	}}
	run := &recorder{threads: map[string][]domainstate.Thread{
		treeKey:          {{ID: "t1"}},
		"notes":          {{ID: "t2"}},
		"deeper":         {{ID: "t3"}},
		other.Spec.Key:   {{ID: "t4"}},
		"elsewhere":      {{ID: "t5"}},
		"outside-folder": {{ID: "t6"}},
	}}
	if err := run.refresher(source, nil).Refresh(spaceID, storedTree()); err != nil {
		t.Fatalf("refresh: %v", err)
	}
	if want := []string{"t1", "t2", "t3"}; !reflect.DeepEqual(run.listed, want) {
		t.Fatalf("threads = %v, want %v", run.listed, want)
	}
}

func TestRefresherStopsAtParentCyclesAmongUserFolders(t *testing.T) {
	notes := hostFolder("f3", "notes", "", "notes")
	notes.Spec.Parent = pointerTo(treeKey)
	loop := hostFolder("f4", "loop", "", "loop")
	loop.Spec.Parent = pointerTo("notes")
	notes.Spec.Parent = pointerTo("loop")
	again := hostFolder("f5", "notes", "", "notes")
	again.Spec.Parent = pointerTo(treeKey)
	source := &folders{listed: []domainspec.Folder{
		hostFolder("f1", repoKey, repoRoot, "crowbar"),
		hostFolder("f2", treeKey, treePath, "feat"),
		again,
		loop,
		notes,
	}}
	run := &recorder{threads: map[string][]domainstate.Thread{
		treeKey: {{ID: "t1"}},
		"notes": {{ID: "t2"}},
		"loop":  {{ID: "t3"}},
	}}
	if err := run.refresher(source, nil).Refresh(spaceID, storedTree()); err != nil {
		t.Fatalf("refresh: %v", err)
	}
	if want := []string{"t1", "t2", "t3"}; !reflect.DeepEqual(run.listed, want) {
		t.Fatalf("threads = %v, want %v", run.listed, want)
	}
}
