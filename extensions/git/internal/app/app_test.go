package app_test

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"reflect"
	"slices"
	"strings"
	"testing"

	"github.com/char2cs/crowbar/extensions/git/tests/world"

	"github.com/char2cs/crowbar/extensions/git/internal/app"
	"github.com/char2cs/crowbar/extensions/git/internal/guest/codec"
	"github.com/char2cs/crowbar/extensions/git/internal/guest/invocation"
	"github.com/char2cs/crowbar/extensions/git/internal/guest/problem"
	"github.com/char2cs/crowbar/extensions/git/tests/fake"
	"github.com/char2cs/crowbar/extensions/git/tests/fake/constraint"
	"github.com/char2cs/crowbar/extensions/git/tests/fake/decoration"
	fakefolder "github.com/char2cs/crowbar/extensions/git/tests/fake/folder"
	fakethread "github.com/char2cs/crowbar/extensions/git/tests/fake/thread"
	"github.com/char2cs/crowbar/extensions/git/tests/fake/turn"
	fakeview "github.com/char2cs/crowbar/extensions/git/tests/fake/view"
)

type serveCase struct {
	name  string
	serve func(w *world.World) error
	check func(t *testing.T, w *world.World)
}

func (tc serveCase) run(t *testing.T) {
	w := world.New(t)
	if err := tc.serve(w); err != nil {
		t.Fatalf("serve: %v", err)
	}
	tc.check(t, w)
}

func serveAddRepo(w *world.World) error {
	_, err := w.Router.Action("git.add-repo", invocation.Call{SpaceID: world.Space}, `{"path":"`+w.Repo.Dir()+`"}`)
	return err
}

func serveBranchOut(w *world.World) error {
	seedThread(w, nil)
	call := invocation.Call{SpaceID: world.Space, FolderKey: w.RepoKey(), ThreadID: "t1", CWD: w.Repo.Dir()}
	_, err := w.Router.Tool("branch_out", call, `{"name":"feat-x"}`)
	return err
}

func requireRepoFolder(
	t *testing.T,
	w *world.World,
) {
	t.Helper()
	listed, err := w.Host.Folders.List(world.Space)
	stored := slices.ContainsFunc(listed, func(folder fakefolder.Folder) bool {
		return folder.Spec.Key == w.RepoKey()
	})
	if err != nil || !stored {
		t.Fatalf("folders = %v, %v", listed, err)
	}
}

func requireQueuedMove(
	t *testing.T,
	w *world.World,
) {
	t.Helper()
	if moves := w.Host.Threads.Moves(); len(moves) != 1 {
		t.Fatalf("moves = %v", moves)
	}
}

func TestBuildServesEventsActionsAndToolsOverTheHost(t *testing.T) {
	cases := []serveCase{
		{"git.add-repo stores the repository folder", serveAddRepo, requireRepoFolder},
		{"branch_out queues the move", serveBranchOut, requireQueuedMove},
	}
	for _, tc := range cases {
		t.Run(tc.name, tc.run)
	}
}

type baseCase struct {
	name  string
	setup func(t *testing.T, w *world.World) invocation.Call
	want  []string
}

func changedPaths(
	t *testing.T,
	value string,
) (paths []string) {
	t.Helper()
	var page struct {
		Files []struct {
			Path string `json:"path"`
		} `json:"files"`
	}
	if err := codec.DecodeJSON([]byte(value), &page); err != nil {
		t.Fatalf("payload %q: %v", value, err)
	}
	for _, file := range page.Files {
		paths = append(paths, file.Path)
	}
	return paths
}

func (tc baseCase) run(t *testing.T) {
	w := world.New(t)
	call := tc.setup(t, w)
	result, err := w.Router.Action("git.diff", call, `{"view":"files"}`)
	if err != nil {
		t.Fatalf("diff: %v", err)
	}
	got := changedPaths(t, result.Value)
	if !slices.Equal(got, tc.want) {
		t.Fatalf("files = %v, want %v", got, tc.want)
	}
}

func repositoryWithAScratchFile(
	t *testing.T,
	w *world.World,
) invocation.Call {
	t.Helper()
	w.SeedRepo(t)
	w.Repo.Write("scratch.txt", "new\n")
	return invocation.Call{SpaceID: world.Space, FolderKey: w.RepoKey(), CWD: w.Repo.Dir()}
}

func worktreeBesideAChangedParent(
	t *testing.T,
	w *world.World,
) invocation.Call {
	t.Helper()
	w.SeedRepo(t)
	key, _ := w.SeedWorktree(t, "feat")
	w.Repo.Write("only-in-parent.txt", "parent\n")
	return invocation.Call{SpaceID: world.Space, FolderKey: key, CWD: world.WorktreePath(key)}
}

func TestDiffBaseIsTheForkPointOfTheOwnedParent(t *testing.T) {
	cases := []baseCase{
		{"a repository diffs its working tree against HEAD", repositoryWithAScratchFile, []string{"scratch.txt"}},
		{"a worktree diffs only what it changed since it left its parent", worktreeBesideAChangedParent, nil},
	}
	for _, tc := range cases {
		t.Run(tc.name, tc.run)
	}
}

type statusView struct {
	Branch string  `json:"branch"`
	Parent *string `json:"parent"`
}

type statusCase struct {
	name       string
	setup      func(t *testing.T, w *world.World) string
	wantBranch string
	wantParent string
	wantKind   problem.ErrorKind
}

func parentOf(view statusView) string {
	if view.Parent == nil {
		return ""
	}
	return *view.Parent
}

func (tc statusCase) run(t *testing.T) {
	w := world.New(t)
	key := tc.setup(t, w)
	result, err := w.Router.Action("git.status", invocation.Call{SpaceID: world.Space, FolderKey: key}, "")
	if tc.wantKind != "" {
		if problem.AsError(err).Kind != tc.wantKind {
			t.Fatalf("err = %v, want kind %s", err, tc.wantKind)
		}
		return
	}
	var view statusView
	if err != nil || codec.DecodeJSON([]byte(result.Value), &view) != nil {
		t.Fatalf("status = %q, %v", result.Value, err)
	}
	if view.Branch != tc.wantBranch || parentOf(view) != tc.wantParent {
		t.Fatalf("payload = %s, want branch %q parent %q", result.Value, tc.wantBranch, tc.wantParent)
	}
}

func repositoryFolder(
	t *testing.T,
	w *world.World,
) string {
	t.Helper()
	w.SeedRepo(t)
	return w.RepoKey()
}

func worktreeFolder(
	t *testing.T,
	w *world.World,
) string {
	t.Helper()
	w.SeedRepo(t)
	key, _ := w.SeedWorktree(t, "feat")
	return key
}

func unknownFolder(
	*testing.T,
	*world.World,
) string {
	return "repo:/nowhere"
}

func TestStatusReadsTheFolderAndItsOwnedParentFromTheTree(t *testing.T) {
	cases := []statusCase{
		{name: "a repository has no parent", setup: repositoryFolder, wantBranch: "main"},
		{name: "a worktree reports the branch of its owned parent", setup: worktreeFolder, wantBranch: "feat", wantParent: "main"},
		{name: "a folder the tree does not know is refused", setup: unknownFolder, wantKind: problem.KindRefused},
	}
	for _, tc := range cases {
		t.Run(tc.name, tc.run)
	}
}

func TestCoreRunsGitThroughTheProcessTable(t *testing.T) {
	repo := fake.NewRepo(t)
	host := fake.NewHost(t.TempDir())
	result, err := app.CoreGit(world.ImportsOver(host, repo), repo.Dir(), "rev-parse", "--abbrev-ref", "HEAD")
	if err != nil {
		t.Fatalf("git: %v", err)
	}
	if result.ExitCode != 0 || result.Stdout != "main\n" {
		t.Fatalf("result = %+v", result)
	}
}

func TestPortsAreBuiltOverTheirOwnHostTables(t *testing.T) {
	host := fake.NewHost(t.TempDir())
	imports := world.ImportsOver(host, fake.NewRepo(t))
	cases := []struct {
		name string
		run  func(t *testing.T)
	}{
		{"the clock reads the clock table", func(t *testing.T) {
			t.Helper()
			if got := app.PortNow(imports); !got.Equal(host.Clock.Now()) {
				t.Fatalf("now = %v, want %v", got, host.Clock.Now())
			}
		}},
		{"names come from the random table", func(t *testing.T) {
			t.Helper()
			first, second := app.PortShortNames(imports)
			if first == "" || first == second {
				t.Fatalf("names = %q, %q", first, second)
			}
		}},
		{"the log writer reaches the log table", func(t *testing.T) {
			t.Helper()
			app.PortWarn(imports, "careful")
			if entries := host.Log.Entries(); len(entries) != 1 || entries[0].Message != "careful" {
				t.Fatalf("entries = %+v", entries)
			}
		}},
	}
	for _, tc := range cases {
		t.Run(tc.name, tc.run)
	}
}

type footerCase struct {
	name      string
	key       func(w *world.World) string
	wantItems int
}

func (tc footerCase) run(t *testing.T) {
	w := world.New(t)
	call := invocation.Call{SpaceID: world.Space, FolderKey: tc.key(w), CWD: w.Repo.Dir()}
	items := w.Router.Slot("new-thread.footer", []invocation.Call{call})
	if len(items) != 1 || len(items[0]) != tc.wantItems {
		t.Fatalf("items = %+v, want %d", items, tc.wantItems)
	}
}

func repositoryKey(w *world.World) string {
	return w.RepoKey()
}

func foreignKey(*world.World) string {
	return "user:folder"
}

func TestBranchOutQueuesTheMoveOfTheThreadIntoANewWorktree(t *testing.T) {
	w := world.New(t)
	seedThread(w, nil)
	call := invocation.Call{SpaceID: world.Space, FolderKey: w.RepoKey(), ThreadID: "t1", CWD: w.Repo.Dir()}
	if _, err := w.Router.Tool("branch_out", call, `{"name":"feat-x"}`); err != nil {
		t.Fatalf("branch_out: %v", err)
	}
	moves := w.Host.Threads.Moves()
	if len(moves) != 1 || moves[0].Prepare == nil {
		t.Fatalf("moves = %+v", moves)
	}
	if *moves[0].Prepare != "git.branch-out-cut" {
		t.Fatalf("prepare = %q", *moves[0].Prepare)
	}
}

func TestAThreadFromOutsideMovesToABranchUnderTheDefaultBranch(t *testing.T) {
	w := world.New(t)
	if err := serveAddRepo(w); err != nil {
		t.Fatalf("add repo: %v", err)
	}
	seedThread(w, nil)
	call := invocation.Call{SpaceID: world.Space, ThreadID: "t1", CWD: t.TempDir()}
	values := `{"name":"feat-x","repository":"` + w.RepoKey() + `"}`
	if _, err := w.Router.Action("git.move-to-branch", call, values); err != nil {
		t.Fatalf("move: %v", err)
	}
	moves := w.Host.Threads.Moves()
	if len(moves) != 1 {
		t.Fatalf("moves = %+v", moves)
	}
	seedThread(w, &moves[0].Folder)
	if _, err := w.Router.Action(*moves[0].Prepare, call, *moves[0].PrepareValues); err != nil {
		t.Fatalf("cut: %v", err)
	}
	cut, found := w.Host.Folders.Find(world.Space, moves[0].Folder)
	if !found || *cut.Spec.Parent != w.RepoKey()+"/branch:main" {
		t.Fatalf("folder = %+v, found %v", cut.Spec, found)
	}
}

func seedThread(
	w *world.World,
	pending *string,
) {
	lastTurn := turn.Info{ID: "turn-1"}
	w.Host.Threads.Seed(fakethread.Info{ID: "t1", SpaceID: world.Space, State: "idle", LastTurn: &lastTurn, PendingMove: pending}, "")
}

func TestNewThreadFooterOffersTheBranchChoiceOnARepository(t *testing.T) {
	cases := []footerCase{
		{"a repository", repositoryKey, 1},
		{"a folder git does not own", foreignKey, 0},
	}
	for _, tc := range cases {
		t.Run(tc.name, tc.run)
	}
}

type lockStep struct {
	action string
	font   string
}

func TestLockAndUnlockRefreshTheRowAtOnce(t *testing.T) {
	w := world.New(t)
	w.SeedRepo(t)
	key, id := w.SeedWorktree(t, "feat")
	call := invocation.Call{SpaceID: world.Space, FolderKey: key, FolderID: id}
	for _, step := range []lockStep{{"git.lock", "mono"}, {"git.unlock", "text"}} {
		if _, err := w.Router.Action(step.action, call, ""); err != nil {
			t.Fatalf("%s: %v", step.action, err)
		}
		shown, found := w.Host.Folders.Find(world.Space, key)
		styled := shown.Spec.Style.Font == step.font && shown.Spec.Style.Label == "feat"
		if !found || !styled {
			t.Fatalf("%s: style = %+v", step.action, shown.Spec.Style)
		}
	}
}

func TestARefusedLockRefreshesNothing(t *testing.T) {
	w := world.New(t)
	id := w.SeedRepo(t)
	key, _ := w.SeedWorktree(t, "feat")
	call := invocation.Call{SpaceID: world.Space, FolderKey: w.RepoKey(), FolderID: id}
	if _, err := w.Router.Action("git.lock", call, ""); err == nil {
		t.Fatal("the home checkout was locked")
	}
	shown, found := w.Host.Folders.Find(world.Space, key)
	if !found || shown.Spec.Style.Label != key {
		t.Fatalf("style = %+v", shown.Spec.Style)
	}
}

type detached struct {
	w      *world.World
	row    fakeview.Target
	key    string
	invoke invocation.Call
}

func detach(t *testing.T) (d detached) {
	t.Helper()
	w := world.New(t)
	if err := serveAddRepo(w); err != nil {
		t.Fatalf("add repo: %v", err)
	}
	row := branchRow(t, w)
	key := w.RepoKey() + "/branch:main"
	call := invocation.Call{
		SpaceID:         world.Space,
		SpaceRoot:       filepath.Dir(w.Repo.Dir()),
		FolderKey:       key,
		FolderID:        row.ID,
		PendingThreadID: "thread-1",
	}
	d = detached{w: w, row: row, key: key, invoke: call}
	d.act(t, "git.detach", "")
	return d
}

func (d detached) act(
	t *testing.T,
	action string,
	values string,
) string {
	t.Helper()
	result, err := d.w.Router.Action(action, d.invoke, values)
	if err != nil {
		t.Fatalf("%s %s: %v", action, values, err)
	}
	return result.Value
}

func (d detached) requireActions(
	t *testing.T,
	want ...string,
) {
	t.Helper()
	var got []string
	for _, shown := range d.w.Host.Decorations.Get(d.row, "row.actions") {
		for _, action := range shown.Actions {
			got = append(got, action.ID)
		}
	}
	if !slices.Equal(got, want) {
		t.Fatalf("actions = %v, want %v", got, want)
	}
}

func (d detached) requireSubtitle(
	t *testing.T,
	key string,
	want string,
) {
	t.Helper()
	folder, _ := d.w.Host.Folders.Find(world.Space, key)
	call := invocation.Call{SpaceID: world.Space, FolderKey: key, FolderID: folder.ID}
	if err := d.w.Router.Event(call, invocation.Event{Name: "fs.changed"}); err != nil {
		t.Fatalf("fs.changed: %v", err)
	}
	shown := d.w.Host.Decorations.Get(fakeview.Target{Kind: fakeview.TargetFolder, ID: folder.ID}, "row.subtitle")
	got := ""
	if len(shown) == 1 {
		got = shown[0].Subtitle.Segments[0].Text
	}
	if got != want {
		t.Fatalf("subtitle of %s = %q, want %q", key, got, want)
	}
}

func TestADetachedBranchRowTakesThreadsLikeAnyWorktree(t *testing.T) {
	d := detach(t)
	footer := d.w.Router.Slot("new-thread.footer", []invocation.Call{d.invoke})
	if len(footer) != 1 || len(footer[0]) != 1 {
		t.Fatalf("footer = %+v", footer)
	}
	if label := footer[0][0].Footer.Fields[0].Kind.Options.Fixed[0].Label; label != "main · this worktree" {
		t.Fatalf("footer label = %q", label)
	}
	for _, thread := range []string{"thread-1", "thread-2"} {
		d.invoke.PendingThreadID = thread
		if got := d.act(t, "git.new-thread", `{"where":"this-worktree"}`); !strings.Contains(got, d.key+`"`) {
			t.Fatalf("%s went to %s", thread, got)
		}
	}
	d.invoke.PendingThreadID = "thread-3"
	child := d.act(t, "git.new-thread", `{"where":"new-branch","name":"child"}`)
	if !strings.Contains(child, d.w.RepoKey()+"/wt:") {
		t.Fatalf("new branch = %s", child)
	}
	folder, _ := d.w.Host.Folders.Find(world.Space, d.key)
	if err := os.WriteFile(filepath.Join(*folder.Spec.Path, "scratch.txt"), []byte("new\n"), 0o600); err != nil {
		t.Fatalf("write: %v", err)
	}
	if got := d.act(t, "git.review-scope", ""); !strings.Contains(got, "scratch.txt") {
		t.Fatalf("review scope = %s", got)
	}
}

func TestADetachedBranchRowShowsWhereEachCheckoutStands(t *testing.T) {
	d := detach(t)
	d.requireActions(t, "git.unlock")
	d.requireSubtitle(t, d.w.RepoKey(), "(detached)")
	d.requireSubtitle(t, d.key, "")
	d.act(t, "git.unlock", "")
	d.requireActions(t, "git.discard", "git.lock")
	d.act(t, "git.lock", "")
	d.requireActions(t, "git.unlock")
}

type refused struct {
	w    *world.World
	key  string
	path string
	call invocation.Call
}

func refusedNewBranch(t *testing.T) (r refused) {
	t.Helper()
	w := world.New(t)
	w.SeedRepo(t)
	w.Repo.Git("branch", "local/taken")
	call := invocation.Call{
		SpaceID:         world.Space,
		SpaceRoot:       filepath.Dir(w.Repo.Dir()),
		FolderKey:       w.RepoKey(),
		PendingThreadID: "thread-1",
	}
	if _, err := w.Router.Action("git.new-thread", call, `{"where":"new-branch","name":"local/taken"}`); err == nil {
		t.Fatal("a taken branch name was accepted")
	}
	operation := w.Host.Operations.Started()[0]
	state, _ := operation.SavedState()
	folder, found := w.Host.Folders.Find(world.Space, *operation.Folder())
	if !found || folder.Spec.Path == nil {
		t.Fatalf("no failed folder: %+v", folder)
	}
	call.RetryOf, call.RetryState, call.PendingThreadID = folder.Spec.Key, state, ""
	w.Repo.Git("branch", "-D", "local/taken")
	return refused{w: w, key: folder.Spec.Key, path: *folder.Spec.Path, call: call}
}

func (r refused) retry(t *testing.T) error {
	t.Helper()
	result, err := r.w.Router.Action("git.retry", r.call, "")
	if err == nil && !strings.Contains(result.Value, r.key) {
		t.Fatalf("retry answered %s", result.Value)
	}
	return err
}

func (r refused) requireFolder(
	t *testing.T,
	phase string,
) {
	t.Helper()
	folder, _ := r.w.Host.Folders.Find(world.Space, r.key)
	if *folder.Spec.Path != r.path || folder.Spec.State.Phase != phase {
		t.Fatalf("folder = %s %+v, want %s %s", *folder.Spec.Path, folder.Spec.State, r.path, phase)
	}
}

func (r refused) requireWorktree(t *testing.T) {
	t.Helper()
	if err := r.retry(t); err != nil {
		t.Fatalf("retry: %v", err)
	}
	r.requireFolder(t, "ready")
	if branch := r.w.Repo.Git("-C", r.path, "symbolic-ref", "--short", "HEAD"); branch != "local/taken" {
		t.Fatalf("branch = %s", branch)
	}
}

type leftoverCase struct {
	name  string
	leave func(t *testing.T, path string)
}

func (tc leftoverCase) run(t *testing.T) {
	r := refusedNewBranch(t)
	tc.leave(t, r.path)
	r.requireWorktree(t)
}

func nothingLeft(
	*testing.T,
	string,
) {
}

func emptyDirectory(
	t *testing.T,
	path string,
) {
	t.Helper()
	if err := os.MkdirAll(path, 0o700); err != nil {
		t.Fatalf("mkdir: %v", err)
	}
}

func TestRetryAfterATakenBranchNameKeepsTheFoldersPath(t *testing.T) {
	cases := []leftoverCase{
		{"the path was never made", nothingLeft},
		{"an empty directory is left there", emptyDirectory},
	}
	for _, tc := range cases {
		t.Run(tc.name, tc.run)
	}
}

func TestAFailedRowWithoutAWorktreeIsRefreshedWithoutErrors(t *testing.T) {
	r := refusedNewBranch(t)
	for _, key := range []string{r.w.RepoKey(), r.key} {
		call := r.call
		call.FolderKey = key
		if err := r.w.Router.Event(call, invocation.Event{Name: "fs.changed"}); err != nil {
			t.Fatalf("fs.changed on %s: %v", key, err)
		}
	}
}

func TestRetryOnAnOccupiedPathFailsUntilItIsFreed(t *testing.T) {
	r := refusedNewBranch(t)
	emptyDirectory(t, r.path)
	kept := filepath.Join(r.path, "mine.txt")
	if err := os.WriteFile(kept, []byte("mine"), 0o600); err != nil {
		t.Fatalf("write: %v", err)
	}
	err := r.retry(t)
	if err == nil || !strings.Contains(err.Error(), "already exists") {
		t.Fatalf("retry over someone's files = %v", err)
	}
	r.requireFolder(t, "failed")
	if err = os.Remove(kept); err != nil {
		t.Fatalf("free the path: %v", err)
	}
	r.requireWorktree(t)
}

type moveCase struct {
	name   string
	moved  func(t *testing.T, d detached) string
	target func(t *testing.T, d detached) string
}

func (tc moveCase) run(t *testing.T) {
	d := detach(t)
	child := tc.moved(t, d)
	d.commit(t, child, "child.txt")
	target := tc.target(t, d)
	d.commit(t, target, "parent.txt")
	tip := d.w.Repo.Git("-C", d.pathOf(target), "rev-parse", "HEAD")
	folder, _ := d.w.Host.Folders.Find(world.Space, child)
	d.invoke = invocation.Call{SpaceID: world.Space, FolderKey: child, FolderID: folder.ID}
	d.act(t, "git.reparent", `{"to-owned-key":"`+target+`"}`)
	moved, _ := d.w.Host.Folders.Find(world.Space, child)
	if moved.Spec.Parent == nil || *moved.Spec.Parent != target {
		t.Fatalf("parent = %v, want %s", moved.Spec.Parent, target)
	}
	if base := d.w.Repo.Git("-C", d.pathOf(child), "rev-parse", "HEAD~1"); base != tip {
		t.Fatalf("child sits on %s, want %s", base, tip)
	}
}

func newChild(
	t *testing.T,
	d detached,
) string {
	t.Helper()
	repo := d.invoke
	repo.FolderKey = d.w.RepoKey()
	return d.branchFrom(t, repo, "child")
}

func unlockedDetachedMain(
	t *testing.T,
	d detached,
) string {
	t.Helper()
	d.act(t, "git.unlock", "")
	return d.key
}

func (d detached) branchFrom(
	t *testing.T,
	call invocation.Call,
	name string,
) string {
	t.Helper()
	result, err := d.w.Router.Action("git.new-thread", call, `{"where":"new-branch","name":"`+name+`"}`)
	if err != nil {
		t.Fatalf("new branch %s: %v", name, err)
	}
	var answered struct {
		Folder string `json:"folder"`
	}
	if err = codec.DecodeJSON([]byte(result.Value), &answered); err != nil {
		t.Fatalf("answer %s: %v", result.Value, err)
	}
	return answered.Folder
}

func (d detached) pathOf(key string) string {
	folder, _ := d.w.Host.Folders.Find(world.Space, key)
	return *folder.Spec.Path
}

func (d detached) commit(
	t *testing.T,
	key string,
	name string,
) {
	t.Helper()
	path := d.pathOf(key)
	if err := os.WriteFile(filepath.Join(path, name), []byte(name), 0o600); err != nil {
		t.Fatalf("write: %v", err)
	}
	d.w.Repo.Git("-C", path, "add", name)
	d.w.Repo.Git("-C", path, "commit", "--quiet", "-m", name)
}

func detachedMain(
	_ *testing.T,
	d detached,
) string {
	return d.key
}

func lockedBranch(
	t *testing.T,
	d detached,
) string {
	t.Helper()
	call := d.invoke
	call.FolderKey, call.PendingThreadID = d.w.RepoKey(), "thread-2"
	key := d.branchFrom(t, call, "release")
	folder, _ := d.w.Host.Folders.Find(world.Space, key)
	call = invocation.Call{SpaceID: world.Space, FolderKey: key, FolderID: folder.ID}
	if _, err := d.w.Router.Action("git.lock", call, ""); err != nil {
		t.Fatalf("lock: %v", err)
	}
	return key
}

func TestABranchRowMovesUnderALockedBranch(t *testing.T) {
	cases := []moveCase{
		{"a new branch onto a held branch that was detached", newChild, detachedMain},
		{"a new branch onto a locked worktree branch", newChild, lockedBranch},
		{"a detached held branch onto a locked worktree branch", unlockedDetachedMain, lockedBranch},
	}
	for _, tc := range cases {
		t.Run(tc.name, tc.run)
	}
}

type toolsCase struct {
	event string
}

func (tc toolsCase) run(t *testing.T) {
	w := world.New(t)
	w.SeedRepo(t)
	call := invocation.Call{SpaceID: world.Space, SpaceRoot: filepath.Dir(w.Repo.Dir())}
	if err := w.Router.Event(call, invocation.Event{Name: tc.event}); err != nil {
		t.Fatalf("%s: %v", tc.event, err)
	}
	facts := w.Host.Log.CurrentFacts()
	complete := w.Host.Log.FactsTitle() == "Programs" && len(facts) == 3
	if !complete || facts[0].Tone != "positive" {
		t.Fatalf("facts = %+v", facts)
	}
}

func TestOpeningEventsReportTheToolsOfTheSpace(t *testing.T) {
	for _, name := range []string{"space.opened", "extension.activated", "permission.granted"} {
		t.Run(name, toolsCase{event: name}.run)
	}
}

type adopted struct {
	Badges  []decoration.Decoration
	Actions []decoration.Decoration
	Rules   []constraint.Constraint
}

func shownOn(
	w *world.World,
	target fakeview.Target,
) adopted {
	return adopted{
		Badges:  w.Host.Decorations.Get(target, "row.badges"),
		Actions: w.Host.Decorations.Get(target, "row.actions"),
		Rules:   w.Host.Constraints.Rules(target),
	}
}

func branchRow(
	t *testing.T,
	w *world.World,
) fakeview.Target {
	t.Helper()
	listed, err := w.Host.Folders.List(world.Space)
	at := slices.IndexFunc(listed, func(folder fakefolder.Folder) bool {
		return strings.HasPrefix(folder.Spec.Key, w.RepoKey()+"/branch:") && folder.Spec.Path == nil
	})
	if err != nil || at < 0 {
		t.Fatalf("no branch row without a worktree in %v, %v", listed, err)
	}
	return fakeview.Target{Kind: fakeview.TargetFolder, ID: listed[at].ID}
}

func switchOff(
	t *testing.T,
	w *world.World,
	target fakeview.Target,
) {
	t.Helper()
	err := errors.Join(
		w.Host.Decorations.Clear(target, "row.badges"),
		w.Host.Decorations.Clear(target, "row.actions"),
		w.Host.Constraints.Clear(target),
	)
	if err != nil {
		t.Fatalf("switch off: %v", err)
	}
}

type reopenedCase struct {
	event string
}

func (tc reopenedCase) run(t *testing.T) {
	w := world.New(t)
	if err := serveAddRepo(w); err != nil {
		t.Fatalf("add repo: %v", err)
	}
	target := branchRow(t, w)
	before := shownOn(w, target)
	decorated := len(before.Badges) > 0 && len(before.Actions) > 0
	if !decorated || len(before.Rules) == 0 {
		t.Fatalf("adoption showed %+v", before)
	}
	switchOff(t, w, target)
	call := invocation.Call{SpaceID: world.Space, SpaceRoot: filepath.Dir(w.Repo.Dir())}
	if err := w.Router.Event(call, invocation.Event{Name: tc.event}); err != nil {
		t.Fatalf("%s: %v", tc.event, err)
	}
	if after := shownOn(w, target); !reflect.DeepEqual(after, before) {
		t.Fatalf("after %s = %+v, want %+v", tc.event, after, before)
	}
}

func TestABranchRowWithoutAWorktreeIsRestoredAfterSwitchingOffAndOn(t *testing.T) {
	for _, name := range []string{"space.opened", "extension.activated", "permission.granted"} {
		t.Run(name, reopenedCase{event: name}.run)
	}
}

func TestAChangedWorktreeAnnouncesItsStatusOnce(t *testing.T) {
	w := world.New(t)
	w.SeedRepo(t)
	key, id := w.SeedWorktree(t, "feat")
	w.SeedWorktree(t, "other")
	w.Host.Threads.Seed(fakethread.Info{ID: "s1", SpaceID: world.Space, State: "idle"}, key)
	call := invocation.Call{SpaceID: world.Space, FolderKey: key, FolderID: id}
	if err := w.Router.Event(call, invocation.Event{Name: "fs.changed"}); err != nil {
		t.Fatalf("fs.changed: %v", err)
	}
	var announced []string
	for _, emitted := range w.Host.Events.Emitted() {
		if emitted.Name == "git.status-changed" {
			announced = append(announced, emitted.Payload)
		}
	}
	want := []string{`{"folderKey":"` + key + `","folderId":"` + id + `","threadIds":["s1"]}`}
	if !slices.Equal(announced, want) {
		t.Fatalf("announced = %v, want %v", announced, want)
	}
}

type vacantCase struct {
	name   string
	values string
	want   string
}

func (c vacantCase) run(r refused) func(t *testing.T) {
	return func(t *testing.T) {
		call := invocation.Call{
			SpaceID:         world.Space,
			SpaceRoot:       r.call.SpaceRoot,
			FolderKey:       r.key,
			PendingThreadID: "thread-2",
		}
		_, err := r.w.Router.Action("git.new-thread", call, c.values)
		if err == nil || !strings.Contains(err.Error(), c.want) {
			t.Fatalf("err = %v, want %q", err, c.want)
		}
	}
}

func TestAThreadUnderARowWhoseRetryFailedIsRefusedInWords(t *testing.T) {
	r := refusedNewBranch(t)
	cases := []vacantCase{
		{name: "new branch", values: `{"where":"new-branch","name":"under"}`, want: "this row cannot start a branch"},
		{name: "this worktree", values: `{"where":"this-worktree"}`, want: "this row has no worktree"},
	}
	for _, tc := range cases {
		t.Run(tc.name, tc.run(r))
	}
}

func TestRetryingAChildOfARowThatWasNeverCheckedOutWorks(t *testing.T) {
	r := refusedNewBranch(t)
	r.w.Repo.Git("branch", "child")
	key := r.w.RepoKey() + "/branch:child"
	spec := fakefolder.Spec{
		SpaceID: world.Space,
		Key:     key,
		Parent:  &r.key,
		Style:   fakefolder.Style{Font: "text", Label: "child", TitleFrom: "thread"},
		State:   fakefolder.State{Phase: fakefolder.PhaseFailed},
	}
	if _, err := r.w.Host.Folders.Upsert(spec, nil); err != nil {
		t.Fatalf("seed: %v", err)
	}
	call := invocation.Call{SpaceID: world.Space, SpaceRoot: r.call.SpaceRoot, FolderKey: key, RetryOf: key}
	if _, err := r.w.Router.Action("git.retry", call, ""); err != nil {
		t.Fatalf("retry: %v", err)
	}
}

func dirty(
	t *testing.T,
	dir string,
) {
	t.Helper()
	err := errors.Join(
		os.WriteFile(filepath.Join(dir, "a.txt"), []byte("changed\n"), 0o600),
		os.WriteFile(filepath.Join(dir, "untracked.txt"), []byte("new\n"), 0o600),
	)
	if err != nil {
		t.Fatalf("dirty %s: %v", dir, err)
	}
}

func TestTheChangesOfADetachedRowCanBeRead(t *testing.T) {
	d := detach(t)
	folder, _ := d.w.Host.Folders.Find(world.Space, d.key)
	path := *folder.Spec.Path
	d.w.Repo.Git("-C", path, "commit", "--quiet", "--allow-empty", "-m", "ahead")
	dirty(t, path)
	d.requireChangedFiles(t, "a.txt", "untracked.txt")
	got := d.act(t, "git.status", "")
	for _, want := range []string{`"branch":"main"`, `"uncommitted":2`} {
		if !strings.Contains(got, want) {
			t.Fatalf("status = %s, want %s", got, want)
		}
	}
	if strings.Contains(got, `"error":"`) {
		t.Fatalf("status = %s", got)
	}
	d.act(t, "git.viewed", "")
}

type sibling struct {
	w      *world.World
	key    string
	call   invocation.Call
	thread fakeview.Target
}

func siblingOfAHeldRow(t *testing.T) (s sibling) {
	t.Helper()
	w := world.New(t)
	if err := serveAddRepo(w); err != nil {
		t.Fatalf("add repo: %v", err)
	}
	key, id := w.SeedWorktree(t, "feat-clean")
	path := world.WorktreePath(key)
	dirty(t, path)
	w.Repo.Git("-C", path, "add", "a.txt")
	w.Repo.Git("-C", path, "commit", "--quiet", "-m", "work")
	w.Host.Threads.Seed(fakethread.Info{ID: "s1", SpaceID: world.Space, State: "idle"}, key)
	call := invocation.Call{SpaceID: world.Space, SpaceRoot: filepath.Dir(w.Repo.Dir()), FolderKey: key, FolderID: id}
	return sibling{w: w, key: key, call: call, thread: fakeview.Target{Kind: fakeview.TargetThread, ID: "s1"}}
}

type standing struct {
	route    string
	review   string
	subtitle string
	status   string
}

func (s sibling) standing(t *testing.T) (got standing) {
	t.Helper()
	if err := s.w.Router.Event(s.call, invocation.Event{Name: "fs.changed"}); err != nil {
		t.Fatalf("fs.changed: %v", err)
	}
	chips := s.w.Host.Decorations.Get(s.thread, "thread-header.chips")
	folder := fakeview.Target{Kind: fakeview.TargetFolder, ID: s.call.FolderID}
	subtitle := s.w.Host.Decorations.Get(folder, "row.subtitle")
	status, err := s.w.Router.Action("git.status", s.call, "")
	if err != nil {
		t.Fatalf("status: %v", err)
	}
	if len(chips) != 2 || len(subtitle) != 1 {
		t.Fatalf("chips = %+v, subtitle = %+v", chips, subtitle)
	}
	var payload struct {
		Files json.RawMessage `json:"files"`
	}
	if err = json.Unmarshal([]byte(status.Value), &payload); err != nil {
		t.Fatalf("status %s: %v", status.Value, err)
	}
	return standing{
		route:    chips[0].Chip.Segments[0].Text,
		review:   fmt.Sprint(chips[1].Chip.Segments),
		subtitle: fmt.Sprint(subtitle[0].Subtitle.Segments),
		status:   string(payload.Files),
	}
}

func TestDetachingTheMainCheckoutKeepsASiblingsCounts(t *testing.T) {
	s := siblingOfAHeldRow(t)
	before := s.standing(t)
	main := s.w.RepoKey() + "/branch:main"
	folder, _ := s.w.Host.Folders.Find(world.Space, main)
	held := invocation.Call{SpaceID: world.Space, SpaceRoot: s.call.SpaceRoot, FolderKey: main, FolderID: folder.ID}
	if _, err := s.w.Router.Action("git.detach", held, ""); err != nil {
		t.Fatalf("detach: %v", err)
	}
	after := s.standing(t)
	repo := filepath.Base(s.w.Repo.Dir())
	if before.route != repo+"/main/feat-clean" || after.route != repo+"/feat-clean" {
		t.Fatalf("route = %s then %s", before.route, after.route)
	}
	after.route, before.route = "", ""
	if after != before {
		t.Fatalf("after detach = %+v, want %+v", after, before)
	}
}

func (s sibling) counted() bool {
	folder := fakeview.Target{Kind: fakeview.TargetFolder, ID: s.call.FolderID}
	shown := s.w.Host.Decorations.Get(folder, "row.subtitle")
	return len(shown) == 1 && strings.Contains(fmt.Sprint(shown[0].Subtitle.Segments), "{+1 positive true} {-1 negative true}")
}

func TestLockingARowHidesItsLineCountsAndUnlockingBringsThemBack(t *testing.T) {
	s := siblingOfAHeldRow(t)
	s.standing(t)
	if !s.counted() {
		t.Fatal("the row shows no counts before it is locked")
	}
	for _, step := range []struct {
		action  string
		counted bool
	}{{"git.lock", false}, {"git.unlock", true}} {
		if _, err := s.w.Router.Action(step.action, s.call, ""); err != nil {
			t.Fatalf("%s: %v", step.action, err)
		}
		if got := s.counted(); got != step.counted {
			t.Fatalf("%s: counts shown = %v, want %v", step.action, got, step.counted)
		}
	}
}

func switched(t *testing.T) (d detached) {
	t.Helper()
	d = detach(t)
	d.act(t, "git.unlock", "")
	d.w.Repo.Git("-C", d.pathOf(d.key), "switch", "--quiet", "-c", "renamed")
	d.requireSubtitle(t, d.key, "renamed")
	return d
}

func TestARowSwitchedToAnotherBranchStillTakesThreadsAndLocks(t *testing.T) {
	d := switched(t)
	footer := d.w.Router.Slot("new-thread.footer", []invocation.Call{d.invoke})
	if label := footer[0][0].Footer.Fields[0].Kind.Options.Fixed[0].Label; label != "renamed · this worktree" {
		t.Fatalf("footer label = %q", label)
	}
	if got := d.act(t, "git.new-thread", `{"where":"this-worktree"}`); !strings.Contains(got, d.key+`"`) {
		t.Fatalf("this worktree = %s", got)
	}
	d.act(t, "git.lock", "")
	d.requireActions(t, "git.unlock")
	d.act(t, "git.unlock", "")
	d.requireActions(t, "git.discard", "git.lock")
}

func TestARowSwitchedToAnotherBranchTakesAMergeAndIsDiscarded(t *testing.T) {
	d := switched(t)
	child := d.branchFrom(t, d.invoke, "kid")
	d.commit(t, child, "kid.txt")
	folder, _ := d.w.Host.Folders.Find(world.Space, child)
	row := d.invoke
	d.invoke = invocation.Call{SpaceID: world.Space, FolderKey: child, FolderID: folder.ID}
	d.act(t, "git.merge", "")
	path := d.pathOf(d.key)
	if _, err := os.Stat(filepath.Join(path, "kid.txt")); err != nil {
		t.Fatalf("merge did not reach %s: %v", path, err)
	}
	d.invoke = row
	d.invoke.Consent = "discard-work-at-risk"
	d.act(t, "git.discard-done", `{"dropBranch":false}`)
	if _, err := os.Stat(path); !os.IsNotExist(err) {
		t.Fatalf("worktree left at %s: %v", path, err)
	}
	if _, found := d.w.Host.Folders.Find(world.Space, d.key); found {
		t.Fatal("the row is still there")
	}
	d.w.Repo.Git("rev-parse", "--verify", "renamed")
}

func TestASquashMergedBranchHasNothingLeftToMerge(t *testing.T) {
	d := switched(t)
	child := d.branchFrom(t, d.invoke, "kid")
	d.commit(t, child, "kid.txt")
	folder, _ := d.w.Host.Folders.Find(world.Space, child)
	d.invoke = invocation.Call{SpaceID: world.Space, FolderKey: child, FolderID: folder.ID}
	d.act(t, "git.merge", `{"strategy":"squash"}`)
	d.requireChangedFiles(t)
	d.commit(t, child, "more.txt")
	d.requireChangedFiles(t, "more.txt")
}

func (d detached) requireChangedFiles(
	t *testing.T,
	want ...string,
) {
	t.Helper()
	d.invoke.CWD = d.pathOf(d.invoke.FolderKey)
	if got := changedPaths(t, d.act(t, "git.diff", `{"view":"files"}`)); !slices.Equal(got, want) {
		t.Fatalf("changed files = %v, want %v", got, want)
	}
}
