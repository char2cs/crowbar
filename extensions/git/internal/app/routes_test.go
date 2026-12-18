package app_test

import (
	"maps"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/char2cs/crowbar/extensions/git/internal/app"
	"github.com/char2cs/crowbar/extensions/git/internal/app/double/store"
	"github.com/char2cs/crowbar/extensions/git/internal/app/double/world"
	"github.com/char2cs/crowbar/extensions/git/internal/app/port"
	"github.com/char2cs/crowbar/extensions/git/internal/bindings/crowbar/extension/types"
	fakeconstraint "github.com/char2cs/crowbar/extensions/git/internal/fake/constraint"
	fakefault "github.com/char2cs/crowbar/extensions/git/internal/fake/fault"
	fakefolder "github.com/char2cs/crowbar/extensions/git/internal/fake/folder"
	"github.com/char2cs/crowbar/extensions/git/internal/fake/view"
	"github.com/char2cs/crowbar/extensions/git/internal/guest"
	"gopkg.in/yaml.v3"
)

const (
	manifestPath   = "../../crowbar.extension.yaml"
	timerPrefix    = "timer:"
	newThreadOpens = "new-thread"
)

type manifestAction struct {
	ID    string         `yaml:"id"`
	Opens map[string]any `yaml:"opens"`
}

type manifestTool struct {
	Name string `yaml:"name"`
}

type manifestTimer struct {
	ID string `yaml:"id"`
}

type manifest struct {
	Contributes struct {
		Actions  []manifestAction `yaml:"actions"`
		Handlers []string         `yaml:"handlers"`
		Slots    []string         `yaml:"slots"`
		Tools    []manifestTool   `yaml:"tools"`
	} `yaml:"contributes"`
	Events struct {
		Subscribe []string `yaml:"subscribe"`
	} `yaml:"events"`
	Schedule []manifestTimer `yaml:"schedule"`
}

func loadManifest(t *testing.T) (declared manifest) {
	t.Helper()
	raw, err := os.ReadFile(manifestPath)
	if err != nil {
		t.Fatalf("read manifest: %v", err)
	}
	if err = yaml.Unmarshal(raw, &declared); err != nil {
		t.Fatalf("parse manifest: %v", err)
	}
	return declared
}

func (m manifest) callableActions() (ids []string) {
	ids = slices.Clone(m.Contributes.Handlers)
	for _, action := range m.Contributes.Actions {
		if _, coreOpens := action.Opens[newThreadOpens]; !coreOpens {
			ids = append(ids, action.ID)
		}
	}
	return ids
}

func (m manifest) subscribedEvents() (events []string) {
	events = append(slices.Clone(m.Events.Subscribe), "extension.activated", "permission.granted")
	for _, timer := range m.Schedule {
		events = append(events, timerPrefix+timer.ID)
	}
	return events
}

func (m manifest) toolNames() (names []string) {
	names = make([]string, 0, len(m.Contributes.Tools))
	for _, tool := range m.Contributes.Tools {
		names = append(names, tool.Name)
	}
	return names
}

func routedIDs[V any](routes map[string]V) []string {
	return slices.Sorted(maps.Keys(routes))
}

func missingFrom(
	wanted []string,
	routed []string,
) (missing []string) {
	for _, id := range wanted {
		if !slices.Contains(routed, id) {
			missing = append(missing, id)
		}
	}
	return missing
}

type coverageCase struct {
	name    string
	wanted  []string
	routed  []string
	allowed []string
}

func (tc coverageCase) run(t *testing.T) {
	missing := missingFrom(tc.wanted, tc.routed)
	if !slices.Equal(missing, tc.allowed) {
		t.Fatalf("manifest ids without a handler = %v, allowed %v", missing, tc.allowed)
	}
	if undeclared := missingFrom(tc.routed, tc.wanted); len(undeclared) != 0 {
		t.Fatalf("handlers the manifest does not declare: %v", undeclared)
	}
}

func TestBuildRoutesEveryManifestEntryAndNothingElse(t *testing.T) {
	declared := loadManifest(t)
	routes, err := app.Build(port.Imports{})
	if err != nil {
		t.Fatalf("build: %v", err)
	}
	cases := []coverageCase{
		{"actions", declared.callableActions(), routedIDs(routes.Actions), nil},
		{"tools", declared.toolNames(), routedIDs(routes.Tools), nil},
		{"events", declared.subscribedEvents(), routedIDs(routes.Events), nil},
		{"slots", declared.Contributes.Slots, routedIDs(routes.Slots), nil},
	}
	for _, tc := range cases {
		t.Run(tc.name, tc.run)
	}
	_, found := routes.Migrations[0]
	if !found || len(routes.Migrations) != 1 {
		t.Fatalf("migrations = %v, want exactly migration 0", slices.Collect(maps.Keys(routes.Migrations)))
	}
	if len(routes.Serves) != 0 {
		t.Fatalf("serves = %v, want none", slices.Collect(maps.Keys(routes.Serves)))
	}
}

type ownedRootsCase struct {
	name    string
	space   string
	folders []fakefolder.FolderSpec
	want    []string
	wantErr bool
}

func (tc ownedRootsCase) run(t *testing.T) {
	known := []types.SpaceInfo{{ID: "s1", Name: "One", Root: "/work/one"}, {ID: "s2", Name: "Two", Root: "/work/two"}, {ID: "s4", Name: "Four", Root: "/"}}
	folders := fakefolder.NewFolders(fakefault.NewFaults(), t.TempDir())
	for _, spec := range tc.folders {
		if _, err := folders.Upsert(spec, nil); err != nil {
			t.Fatal(err)
		}
	}
	roots := app.NewOwnedRoots(store.SpaceTable(known, types.ErrorNotFound("s3")), store.FolderTable(folders))
	got, err := roots.Roots(tc.space)
	if (err != nil) != tc.wantErr || !slices.Equal(got, tc.want) {
		t.Fatalf("roots = %v, err = %v", got, err)
	}
}

func TestOwnedRootsAddTheDirectoryOfEachWorktreeOutsideTheSpaceRoot(t *testing.T) {
	cases := []ownedRootsCase{
		{name: "no folders", space: "s1", want: []string{"/work/one"}},
		{name: "unknown Space", space: "s3", wantErr: true},
		{
			name:  "worktree outside the Space root adds its directory",
			space: "s1",
			folders: []fakefolder.FolderSpec{
				worktreeSpec("s1", "/work/one", "/home/.crowbar/spaces/s1/git/feat.1"),
				worktreeSpec("s1", "/work/one", "/work/one/inside"),
				worktreeSpec("s2", "/work/two", "/home/.crowbar/spaces/s2/git/other.1"),
			},
			want: []string{"/work/one", "/home/.crowbar/spaces/s1/git"},
		},
		{
			name:    "worktree below a Space rooted at the filesystem root adds nothing",
			space:   "s4",
			folders: []fakefolder.FolderSpec{worktreeSpec("s4", "/", "/work/feat.1")},
			want:    []string{"/"},
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, tc.run)
	}
}

func worktreeSpec(
	space string,
	root string,
	path string,
) fakefolder.FolderSpec {
	return fakefolder.FolderSpec{SpaceID: space, Key: "repo:" + root + "/wt:" + path, Path: &path}
}

func listThreadsText(
	t *testing.T,
	w *world.World,
	call guest.Call,
) string {
	outcome, err := w.Router.Tool("list_review_threads", call, "{}")
	if err != nil {
		t.Fatalf("list_review_threads: %v", err)
	}
	return outcome.Result.Text
}

func TestAgentToolsSeeWhatTheReviewPagePosted(t *testing.T) {
	w := world.New(t)
	call := guest.Call{SpaceID: world.Space, FolderKey: w.RepoKey(), OwnedFolder: "o1"}
	if text := listThreadsText(t, w, call); strings.Contains(text, "note") {
		t.Fatalf("before the post: %q", text)
	}
	if _, err := w.Router.Action("git.review-post", call, reviewPost); err != nil {
		t.Fatalf("post: %v", err)
	}
	if text := listThreadsText(t, w, call); !strings.Contains(text, "note") {
		t.Fatalf("after the post: %q", text)
	}
}

func TestIdentityComesFromTheGitConfigOfTheCheckout(t *testing.T) {
	w := world.New(t)
	w.Repo.Git("config", "user.name", "Ana")
	w.Repo.Git("config", "user.email", "ana@example.com")
	result, err := w.Router.Action("git.identity", guest.Call{SpaceID: world.Space, CWD: w.Repo.Dir()}, "")
	if err != nil || !strings.Contains(result.Value, "ana@example.com") {
		t.Fatalf("identity = %q, %v", result.Value, err)
	}
}

const reviewPost = `{"workspace":"o1","filePath":"README.md","lineNumber":10,"startLine":8,"endLine":12,"side":"left","author":"me","isAgent":false,"body":"note"}`

func listedThreads(
	t *testing.T,
	w *world.World,
) int {
	call := guest.Call{SpaceID: world.Space, FolderKey: w.RepoKey()}
	result, err := w.Router.Action("git.review-list", call, `{"workspace":"o1"}`)
	if err != nil {
		t.Fatalf("list: %v", err)
	}
	var listed []map[string]any
	if err = guest.DecodeJSON([]byte(result.Value), &listed); err != nil {
		t.Fatalf("payload %q: %v", result.Value, err)
	}
	return len(listed)
}

func TestReviewThreadsPostedThroughTheRouterAreStoredAndListed(t *testing.T) {
	w := world.New(t)
	if got := listedThreads(t, w); got != 0 {
		t.Fatalf("before the post: %d threads", got)
	}
	call := guest.Call{SpaceID: world.Space, FolderKey: w.RepoKey()}
	if _, err := w.Router.Action("git.review-post", call, reviewPost); err != nil {
		t.Fatalf("post: %v", err)
	}
	if got := listedThreads(t, w); got != 1 {
		t.Fatalf("after the post: %d threads", got)
	}
}

func TestAddRepoRefusesAFolderOutsideTheSpace(t *testing.T) {
	w := world.New(t)
	_, err := w.Router.Action("git.add-repo", guest.Call{SpaceID: world.Space}, `{"path":"/elsewhere"}`)
	if guest.AsError(err).Kind != guest.KindRefused {
		t.Fatalf("err = %v, want refused", err)
	}
}

type rootsCase struct {
	name    string
	space   string
	want    []string
	wantErr bool
}

func (tc rootsCase) run(t *testing.T) {
	known := []types.SpaceInfo{{ID: "s1", Name: "One", Root: "/work/one"}, {ID: "s2", Name: "Two", Root: "/work/two"}}
	roots := app.NewSpaceRoots(store.SpaceTable(known, types.ErrorNotFound("s3")))
	got, err := roots.Roots(tc.space)
	if (err != nil) != tc.wantErr || !slices.Equal(got, tc.want) {
		t.Fatalf("roots = %v, err = %v", got, err)
	}
}

func TestSpaceRootsAreTheRootOfTheSpaceAskedFor(t *testing.T) {
	cases := []rootsCase{
		{name: "first Space", space: "s1", want: []string{"/work/one"}},
		{name: "second Space", space: "s2", want: []string{"/work/two"}},
		{name: "unknown Space", space: "s3", wantErr: true},
	}
	for _, tc := range cases {
		t.Run(tc.name, tc.run)
	}
}

type lockCase struct {
	name       string
	action     string
	wantLocked bool
}

func (tc lockCase) in(
	w *world.World,
	call guest.Call,
	target view.Target,
) func(t *testing.T) {
	return func(t *testing.T) {
		if _, err := w.Router.Action(tc.action, call, ""); err != nil {
			t.Fatalf("%s: %v", tc.action, err)
		}
		if got := writesDenied(w.Host.Constraints.Rules(target)); got != tc.wantLocked {
			t.Fatalf("writes denied = %v, want %v", got, tc.wantLocked)
		}
	}
}

func writesDenied(rules []fakeconstraint.Constraint) bool {
	return slices.ContainsFunc(rules, func(rule fakeconstraint.Constraint) bool {
		return rule.On == "file-write" && rule.Effect == "deny"
	})
}

func TestLockActionsWriteAndLiftTheFolderConstraints(t *testing.T) {
	w := world.New(t)
	w.SeedRepo(t)
	key, id := w.SeedWorktree(t, "feat")
	target := view.Target{Kind: view.TargetFolder, ID: id}
	call := guest.Call{SpaceID: world.Space, FolderKey: key, FolderID: id}
	cases := []lockCase{
		{"lock", "git.lock", true},
		{"unlock", "git.unlock", false},
	}
	for _, tc := range cases {
		t.Run(tc.name, tc.in(w, call, target))
	}
}

func TestSpaceOpenedReconcilesTheRepositoryFoldersOfTheSpace(t *testing.T) {
	w := world.New(t)
	w.SeedRepo(t)
	if err := w.Router.Event(guest.Call{SpaceID: world.Space}, guest.Event{Name: "space.opened"}); err != nil {
		t.Fatalf("space.opened: %v", err)
	}
	if listed, err := w.Host.Folders.List(world.Space); err != nil || len(listed) == 0 {
		t.Fatalf("folders = %v, %v", listed, err)
	}
}

type workingCase struct {
	name  string
	fault *fakefault.Error
	want  string
}

func (tc workingCase) run(t *testing.T) {
	w := world.New(t)
	w.SeedRepo(t)
	w.Repo.Write("scratch.txt", "from disk\n")
	if err := w.Host.Fs.Write(filepath.Join(w.Repo.Dir(), "scratch.txt"), []byte("from fs")); err != nil {
		t.Fatalf("mirror file: %v", err)
	}
	if tc.fault != nil {
		w.Host.Faults.Inject(fakefault.CallFsRead, *tc.fault, 1)
	}
	call := guest.Call{SpaceID: world.Space, FolderKey: w.RepoKey(), CWD: w.Repo.Dir()}
	result, err := w.Router.Action("git.diff", call, `{"view":"sides","path":"scratch.txt"}`)
	if err != nil {
		t.Fatalf("sides: %v", err)
	}
	if got := newSide(t, result.Value); got != tc.want {
		t.Fatalf("sides = %s, want new %q", result.Value, tc.want)
	}
}

func newSide(
	t *testing.T,
	value string,
) string {
	var texts struct {
		New *string `json:"new"`
	}
	if err := guest.DecodeJSON([]byte(value), &texts); err != nil || texts.New == nil {
		t.Fatalf("sides = %s: %v", value, err)
	}
	return *texts.New
}

func TestWorkingSideFallsBackToGitWhenTheFsGrantDoesNotReach(t *testing.T) {
	cases := []workingCase{
		{"the fs grant reaches the file", nil, "from fs"},
		{"the fs refuses the read", faultOf(fakefault.KindDeniedRefused), "from disk\n"},
		{"the fs needs approval", faultOf(fakefault.KindDeniedNeedsApproval), "from disk\n"},
	}
	for _, tc := range cases {
		t.Run(tc.name, tc.run)
	}
}

func faultOf(kind fakefault.ErrorKind) *fakefault.Error {
	failure := fakefault.NewError(kind, "no grant")
	return &failure
}
