package folder_test

import (
	"errors"
	"reflect"
	"testing"

	spec "github.com/char2cs/crowbar/extensions/git/internal/host/folder/spec"
	style "github.com/char2cs/crowbar/extensions/git/internal/host/folder/style"
	state "github.com/char2cs/crowbar/extensions/git/internal/host/thread/state"
	listing "github.com/char2cs/crowbar/extensions/git/internal/ignore/listing"
	scope "github.com/char2cs/crowbar/extensions/git/internal/lock/scope"
	site "github.com/char2cs/crowbar/extensions/git/internal/lock/site"
	porcelain "github.com/char2cs/crowbar/extensions/git/internal/status/porcelain"
	worktreecheckout "github.com/char2cs/crowbar/extensions/git/internal/worktree/checkout"

	"github.com/char2cs/crowbar/extensions/git/internal/decorate/checkout"
	"github.com/char2cs/crowbar/extensions/git/internal/decorate/mark"
	"github.com/char2cs/crowbar/extensions/git/internal/folder/owner"
	"github.com/char2cs/crowbar/extensions/git/internal/folder/record"
	"github.com/char2cs/crowbar/extensions/git/internal/folder/store"
	"github.com/char2cs/crowbar/extensions/git/internal/forge/pull"
	wire "github.com/char2cs/crowbar/extensions/git/internal/wire/folder"
	"github.com/char2cs/crowbar/extensions/git/internal/wire/folder/refresh"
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
	snapshot porcelain.Snapshot
	threads  map[string][]state.Thread
	pull     *pull.PRInfo
	checkout checkout.Checkout
	listed   []string
	ignored  listing.Checkout
	locked   site.Folder
	bases    []string
	flags    []string
	asked    []string
	failures map[string]error
	state    pull.State
	polled   []string
	emitted  []string
	released []string
}

func (r *recorder) Emit(
	name string,
	payload string,
) error {
	r.emitted = append(r.emitted, name+" "+payload)
	return r.failures["emit"]
}

func (r *recorder) SyncProtected(folder site.Folder) error {
	r.calls = append(r.calls, "protect")
	r.locked = folder
	return r.failures["protect"]
}

func (r *recorder) IgnoredFlag(repo string) (
	flag string,
	err error,
) {
	r.asked = append(r.asked, repo)
	return "--ignored=matching", r.failures["config"]
}

func (r *recorder) ReadWith(
	dir string,
	base string,
	ignored string,
) (
	snap porcelain.Snapshot,
	err error,
) {
	r.calls = append(r.calls, "status")
	r.bases = append(r.bases, base)
	r.flags = append(r.flags, ignored)
	return r.snapshot, r.failures["status"]
}

func (r *recorder) Refresh(
	entry checkout.Checkout,
	threads []string,
) error {
	r.calls = append(r.calls, "decorate")
	r.checkout, r.listed = entry, threads
	return r.failures["decorate"]
}

func (r *recorder) Release(thread string) error {
	r.released = append(r.released, thread)
	return r.failures["release"]
}

func (r *recorder) Sync(
	space string,
	entry listing.Checkout,
) error {
	r.calls = append(r.calls, "ignore")
	r.ignored = entry
	return r.failures["ignore"]
}

func (r *recorder) SyncUnprotected(folder site.Folder) error {
	r.calls = append(r.calls, "lock")
	r.locked = folder
	return r.failures["lock"]
}

func (r *recorder) List(folder string) (
	listed []state.Thread,
	err error,
) {
	return r.threads[folder], r.failures["threads"]
}

func (r *recorder) PollOnView(
	cwd string,
	branch string,
) (
	current pull.State,
	err error,
) {
	r.polled = append(r.polled, branch)
	return pull.State{Protected: r.state.Protected, PR: r.pull}, r.failures["pull"]
}

func (r *recorder) refresher(
	source *folders,
	entries []worktreecheckout.Entry,
) wire.Refresher {
	return wire.NewRefresher(refresh.Refresh{
		Index:       source,
		Lister:      lister{entries: entries},
		Statuses:    r,
		Decorations: r,
		Ignores:     r,
		Locks:       r,
		Threads:     r,
		Pulls:       r,
	}, r)
}

func hostFolder(
	id string,
	key string,
	path string,
	label string,
) spec.Folder {
	item := spec.Spec{SpaceID: spaceID, Key: key, Style: style.Style{Icon: "icon-" + label, Label: label}}
	if path != "" {
		item.Path = pointerTo(path)
	}
	return spec.Folder{ID: id, Spec: item}
}

func storedTree() store.Entry {
	return store.Entry{ID: "f2", Spec: record.Spec{Key: treeKey, Parent: pointerTo(repoKey), Path: pointerTo(treePath)}}
}

func TestRefresherRunsDecorationsIgnoresAndLockInOrder(t *testing.T) {
	source := &folders{listed: []spec.Folder{
		hostFolder("f1", repoKey, repoRoot, "crowbar"),
		hostFolder("f2", treeKey, treePath, "feat"),
	}}
	run := &recorder{
		snapshot: porcelain.Snapshot{
			Branch:    "feat",
			Added:     3,
			Deleted:   1,
			Entries:   []porcelain.Entry{{Path: "a.go", Kind: porcelain.KindModified}, {Path: "b.go", Kind: porcelain.KindModified}},
			Conflicts: []string{"b.go"},
		},
		threads: map[string][]state.Thread{treeKey: {{ID: "t1"}, {ID: "t2"}}},
	}
	entries := []worktreecheckout.Entry{{Path: repoRoot, Branch: "main"}, {Path: treePath, Branch: "feat"}}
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
		Place:   checkout.Place{Repo: "crowbar", RepoIcon: "icon-crowbar", Parent: "main", Base: "main", Branch: "feat"},
		Added:   3,
		Deleted: 1,
		Entries: []mark.Entry{{Path: "a.go", Kind: mark.KindModified}, {Path: "b.go", Kind: mark.KindModified, Conflicted: true}},
	}
	sameThreads := reflect.DeepEqual(run.listed, []string{"t1", "t2"})
	sameCheckout := reflect.DeepEqual(run.checkout, wantCheckout) && sameThreads
	if !sameCheckout || run.bases[0] != "main" {
		t.Fatalf("checkout = %+v threads = %v bases = %v", run.checkout, run.listed, run.bases)
	}
	wantIgnore := listing.Checkout{Key: treeKey, Root: treePath, Kind: listing.KindWorktree, BadgeKey: repoKey}
	wantLock := site.Folder{ID: "f2", Owner: treeKey, Kind: scope.KindWorktree}
	if !reflect.DeepEqual(run.ignored, wantIgnore) || run.locked != wantLock {
		t.Fatalf("ignored = %+v locked = %+v", run.ignored, run.locked)
	}
}

func TestRefresherHandsTheSnapshotsIgnoredAndUntrackedEntriesToTheSync(t *testing.T) {
	source := &folders{listed: []spec.Folder{hostFolder("f2", treeKey, treePath, "feat")}}
	run := &recorder{snapshot: porcelain.Snapshot{Entries: []porcelain.Entry{
		{Path: "scratch/venv/", Kind: porcelain.KindIgnored},
		{Path: "new.go", Kind: porcelain.KindUntracked},
		{Path: "out.log", Kind: porcelain.KindIgnored},
		{Path: "changed.go", Kind: porcelain.KindModified},
	}}}
	if err := run.refresher(source, nil).Refresh(spaceID, storedTree()); err != nil {
		t.Fatalf("refresh: %v", err)
	}
	if want := []string{"scratch/venv/", "out.log"}; !reflect.DeepEqual(run.ignored.IgnoredEntries, want) {
		t.Fatalf("ignored = %v, want %v", run.ignored.IgnoredEntries, want)
	}
	if want := []string{"new.go"}; !reflect.DeepEqual(run.ignored.UntrackedEntries, want) {
		t.Fatalf("untracked = %v, want %v", run.ignored.UntrackedEntries, want)
	}
}

type parentCase struct {
	name     string
	stored   store.Entry
	listed   []spec.Folder
	wantBase string
	wantKind listing.Kind
	ignores  bool
}

func (tc parentCase) run(t *testing.T) {
	run := &recorder{}
	if err := run.refresher(&folders{listed: tc.listed}, nil).Refresh(spaceID, tc.stored); err != nil {
		t.Fatalf("refresh: %v", err)
	}
	synced := run.ignored.Key != ""
	kindMatches := !synced || run.ignored.Kind == tc.wantKind
	placed := run.bases[0] == tc.wantBase && synced == tc.ignores
	if !placed || !kindMatches {
		t.Fatalf("base = %q ignored = %+v", run.bases[0], run.ignored)
	}
}

func TestRefresherRunsNothingInAFolderThatIsGone(t *testing.T) {
	cases := map[string][]worktreecheckout.Entry{
		"removed": {{Path: repoRoot, Branch: "main"}},
		"pruned":  {{Path: repoRoot, Branch: "main"}, {Path: treePath, Branch: "feat", Prunable: true}},
	}
	for name, entries := range cases {
		t.Run(name, func(t *testing.T) {
			requireUntouched(t, entries)
		})
	}
}

func TestRefresherKeepsRowsGitSpellsAnotherWay(t *testing.T) {
	cases := map[string]string{
		"behind a symlinked home":        "/mnt/disk/spaces/s1/git/feat.1",
		"listed as a git directory only": "",
	}
	for name, listedAs := range cases {
		t.Run(name, func(t *testing.T) {
			requireRead(t, listedAs)
		})
	}
}

func requireRead(
	t *testing.T,
	listedAs string,
) {
	t.Helper()
	path, key := "/home/u/.crowbar/spaces/s1/git/feat.1", treeKey
	stored := store.Entry{ID: "f2", Spec: record.Spec{Key: treeKey, Parent: pointerTo(repoKey), Path: pointerTo(path)}}
	if listedAs == "" {
		path, key = repoRoot, repoKey
		stored = store.Entry{ID: "f1", Spec: record.Spec{Key: repoKey, Path: pointerTo(repoRoot)}}
	}
	asked := []string{}
	run := &recorder{snapshot: porcelain.Snapshot{Branch: "feat"}}
	refresher := wire.NewRefresher(refresh.Refresh{
		Index:       &folders{listed: []spec.Folder{hostFolder("f", key, path, "feat")}},
		Lister:      lister{entries: []worktreecheckout.Entry{{Path: "/sep.git", Branch: "main"}, {Path: listedAs, Branch: "feat"}}, asked: &asked},
		Statuses:    run,
		Decorations: run,
		Ignores:     run,
		Locks:       run,
		Threads:     run,
		Pulls:       run,
	}, run)
	if err := refresher.Refresh(spaceID, stored); err != nil {
		t.Fatalf("refresh: %v", err)
	}
	if len(run.bases) != 1 || len(run.released) != 0 {
		t.Fatalf("status reads = %v, released = %v", run.bases, run.released)
	}
}

func requireUntouched(
	t *testing.T,
	entries []worktreecheckout.Entry,
) {
	t.Helper()
	asked := []string{}
	source := &folders{listed: []spec.Folder{hostFolder("f2", treeKey, treePath, "feat")}}
	run := &recorder{threads: map[string][]state.Thread{treeKey: {{ID: "t1"}}}}
	refresher := wire.NewRefresher(refresh.Refresh{
		Index:       source,
		Lister:      lister{entries: entries, asked: &asked},
		Statuses:    run,
		Decorations: run,
		Ignores:     run,
		Locks:       run,
		Threads:     run,
		Pulls:       run,
	}, run)
	if err := refresher.Refresh(spaceID, storedTree()); err != nil {
		t.Fatalf("refresh: %v", err)
	}
	if len(run.bases) != 0 {
		t.Fatalf("status read in a folder that is gone: %v", run.bases)
	}
	if !reflect.DeepEqual(run.released, []string{"t1"}) {
		t.Fatalf("released = %v", run.released)
	}
}

func TestRefresherReadsEachListOnceForAllTheFoldersOfACall(t *testing.T) {
	asked := []string{}
	source := &folders{listed: []spec.Folder{
		hostFolder("f1", repoKey, repoRoot, "crowbar"),
		hostFolder("f2", treeKey, treePath, "feat"),
	}}
	run := &recorder{snapshot: porcelain.Snapshot{Branch: "feat"}}
	refresher := wire.NewRefresher(refresh.Refresh{
		Index:       source,
		Lister:      lister{entries: []worktreecheckout.Entry{{Path: repoRoot, Branch: "main"}, {Path: treePath, Branch: "feat"}}, asked: &asked},
		Statuses:    run,
		Decorations: run,
		Ignores:     run,
		Locks:       run,
		Threads:     run,
		Pulls:       run,
	}, run)
	stored := []store.Entry{storedTree(), storedTree(), storedTree()}
	if err := refresher.Refresh(spaceID, stored...); err != nil {
		t.Fatalf("refresh: %v", err)
	}
	if source.lists != 1 || !reflect.DeepEqual(asked, []string{repoRoot}) {
		t.Fatalf("folder lists = %d, worktree listings = %v", source.lists, asked)
	}
	if !reflect.DeepEqual(run.bases, []string{"main", "main", "main"}) {
		t.Fatalf("bases = %v", run.bases)
	}
	sameFlags := reflect.DeepEqual(run.flags, []string{"--ignored=matching", "--ignored=matching", "--ignored=matching"})
	if !reflect.DeepEqual(run.asked, []string{repoRoot}) || !sameFlags {
		t.Fatalf("settings read = %v, flags = %v", run.asked, run.flags)
	}
}

func TestRefresherTreatsRepoAndPlaceholderParents(t *testing.T) {
	placeholderKey := owner.BranchKey(repoRoot, "dev")
	cases := []parentCase{
		{
			name:     "repo without parent",
			stored:   store.Entry{ID: "f1", Spec: record.Spec{Key: repoKey, Path: pointerTo(repoRoot)}},
			listed:   []spec.Folder{hostFolder("f1", repoKey, repoRoot, "crowbar")},
			wantKind: listing.KindRepo,
			ignores:  true,
		},
		{
			name:     "placeholder parent",
			stored:   store.Entry{ID: "f2", Spec: record.Spec{Key: treeKey, Parent: &placeholderKey, Path: pointerTo(treePath)}},
			listed:   []spec.Folder{hostFolder("f3", placeholderKey, "", "dev")},
			wantBase: "dev",
			wantKind: listing.KindWorktree,
			ignores:  true,
		},
		{
			name:     "a branch row with a path is synced as a worktree",
			stored:   store.Entry{ID: "f3", Spec: record.Spec{Key: placeholderKey, Path: pointerTo(treePath)}},
			listed:   []spec.Folder{hostFolder("f3", placeholderKey, treePath, "dev")},
			wantKind: listing.KindWorktree,
			ignores:  true,
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, tc.run)
	}
}

type skipCase struct {
	name   string
	stored store.Entry
}

func (tc skipCase) run(t *testing.T) {
	run := &recorder{}
	if err := run.refresher(&folders{}, nil).Refresh(spaceID, tc.stored); err != nil || len(run.calls) != 0 {
		t.Fatalf("err = %v calls = %v", err, run.calls)
	}
}

func TestRefresherSkipsFoldersItDoesNotOwnOrWithoutPath(t *testing.T) {
	cases := []skipCase{
		{"user folder", store.Entry{Spec: record.Spec{Key: "notes", Path: pointerTo("/n")}}},
		{"no path", store.Entry{Spec: record.Spec{Key: treeKey}}},
		{"empty path", store.Entry{Spec: record.Spec{Key: treeKey, Path: pointerTo("")}}},
	}
	for _, tc := range cases {
		t.Run(tc.name, tc.run)
	}
}

func TestRefresherKeepsGoingAndJoinsEveryFailure(t *testing.T) {
	statusFail, ignoreFail, lockFail := errors.New("status"), errors.New("ignore"), errors.New("lock")
	run := &recorder{failures: map[string]error{"status": statusFail, "ignore": ignoreFail, "lock": lockFail}}
	source := &folders{listed: []spec.Folder{hostFolder("f1", repoKey, repoRoot, "crowbar")}}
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

func TestRefresherLocksABranchRowWithoutAWorktreeAndReadsNothing(t *testing.T) {
	key := owner.BranchKey(repoRoot, "dev")
	source := &folders{}
	run := &recorder{}
	stored := store.Entry{ID: "f3", Spec: record.Spec{Key: key, Parent: pointerTo(repoKey)}}
	if err := run.refresher(source, nil).Refresh(spaceID, stored); err != nil {
		t.Fatalf("refresh: %v", err)
	}
	want := site.Folder{ID: "f3", Owner: key, Kind: scope.KindPlaceholder}
	lockedOnly := run.locked == want && source.lists == 0
	if !reflect.DeepEqual(run.calls, []string{"protect"}) || !lockedOnly {
		t.Fatalf("calls = %v locked = %+v lists = %d", run.calls, run.locked, source.lists)
	}
}

func TestRefresherReadsNothingFromAnUnfinishedRowWithoutAWorktree(t *testing.T) {
	for _, phase := range []record.Phase{record.PhaseFailed, record.PhaseBusy} {
		run := &recorder{}
		stored := store.Entry{ID: "f2", Spec: record.Spec{Key: treeKey, Path: pointerTo(treePath), State: record.State{Phase: phase}}}
		if err := run.refresher(&folders{}, nil).Refresh(spaceID, stored); err != nil {
			t.Fatalf("refresh %s: %v", phase, err)
		}
		if !reflect.DeepEqual(run.calls, []string{"lock"}) {
			t.Fatalf("%s: calls = %v", phase, run.calls)
		}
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
		snapshot: porcelain.Snapshot{Branch: tc.branch},
		pull:     tc.pull,
		failures: map[string]error{"pull": tc.failure},
	}
	source := &folders{listed: []spec.Folder{hostFolder("f1", repoKey, repoRoot, "crowbar")}}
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
	source := &folders{listed: []spec.Folder{
		hostFolder("f1", repoKey, repoRoot, "crowbar"),
		hostFolder("f2", treeKey, treePath, "feat"),
		notes,
		deeper,
		other,
		nestedUnderOther,
	}}
	run := &recorder{threads: map[string][]state.Thread{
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
	source := &folders{listed: []spec.Folder{
		hostFolder("f1", repoKey, repoRoot, "crowbar"),
		hostFolder("f2", treeKey, treePath, "feat"),
		again,
		loop,
		notes,
	}}
	run := &recorder{threads: map[string][]state.Thread{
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

type protectionCase struct {
	name     string
	branch   string
	state    pull.State
	failures map[string]error
	synced   string
	polls    []string
	want     error
}

func (tc protectionCase) run(t *testing.T) {
	run := &recorder{snapshot: porcelain.Snapshot{Branch: tc.branch}, state: tc.state, failures: tc.failures}
	source := &folders{listed: []spec.Folder{hostFolder("f1", repoKey, repoRoot, "crowbar")}}
	err := run.refresher(source, nil).Refresh(spaceID, storedTree())
	if !errors.Is(err, tc.want) {
		t.Fatalf("err = %v, want %v", err, tc.want)
	}
	wantCalls := []string{"status", "decorate", "ignore", tc.synced}
	if !reflect.DeepEqual(run.calls, wantCalls) || !reflect.DeepEqual(run.polled, tc.polls) {
		t.Fatalf("calls = %v polled = %v", run.calls, run.polled)
	}
	if want := (site.Folder{ID: "f2", Owner: treeKey, Kind: scope.KindWorktree}); run.locked != want {
		t.Fatalf("locked = %+v", run.locked)
	}
}

func TestRefresherLocksABranchTheForgeProtects(t *testing.T) {
	protected := pull.State{Protected: true}
	cases := []protectionCase{
		{name: "protected", branch: "feat", state: protected, synced: "protect", polls: []string{"feat"}},
		{name: "unprotected", branch: "feat", synced: "lock", polls: []string{"feat"}},
		{name: "detached", state: protected, synced: "lock"},
		{name: "poll failure", branch: "feat", state: protected, failures: map[string]error{"pull": errBoom}, synced: "lock", polls: []string{"feat"}},
		{name: "protecting fails", branch: "feat", state: protected, failures: map[string]error{"protect": errBoom}, synced: "protect", polls: []string{"feat"}, want: errBoom},
	}
	for _, tc := range cases {
		t.Run(tc.name, tc.run)
	}
}

type announceCase struct {
	name     string
	failures map[string]error
	emitted  []string
	want     error
}

func (tc announceCase) run(t *testing.T) {
	run := &recorder{failures: tc.failures}
	err := run.refresher(&folders{}, nil).Refresh(spaceID, storedTree())
	if !errors.Is(err, tc.want) || !reflect.DeepEqual(run.emitted, tc.emitted) {
		t.Fatalf("err = %v emitted = %v", err, run.emitted)
	}
}

func TestRefresherAnnouncesTheStatusItPushed(t *testing.T) {
	changed := []string{`git.status-changed {"folderKey":"repo:/r/wt:/w","folderId":"f2"}`}
	cases := []announceCase{
		{name: "pushed", emitted: changed},
		{name: "status unread", failures: map[string]error{"status": errBoom}, want: errBoom},
		{name: "decorations refused", failures: map[string]error{"decorate": errBoom}, want: errBoom},
		{name: "announcing fails", failures: map[string]error{"emit": errBoom}, emitted: changed, want: errBoom},
	}
	for _, tc := range cases {
		t.Run(tc.name, tc.run)
	}
}
