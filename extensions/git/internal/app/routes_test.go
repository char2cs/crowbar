package app_test

import (
	"encoding/json"
	"maps"
	"os"
	"path/filepath"
	"reflect"
	"slices"
	"strings"
	"testing"

	"github.com/char2cs/crowbar/extensions/git/internal/checkout"
	made "github.com/char2cs/crowbar/extensions/git/internal/checkout/record"
	"github.com/char2cs/crowbar/extensions/git/internal/cli"
	"github.com/char2cs/crowbar/extensions/git/internal/hosting"
	"github.com/char2cs/crowbar/extensions/git/internal/hosting/record"
	"github.com/char2cs/crowbar/extensions/guest/slot"

	"gopkg.in/yaml.v3"

	"github.com/char2cs/crowbar/extensions/git/internal/app"
	"github.com/char2cs/crowbar/extensions/git/internal/host"
	fakeconstraint "github.com/char2cs/crowbar/extensions/git/tests/fake/constraint"
	fakefault "github.com/char2cs/crowbar/extensions/git/tests/fake/fault"
	"github.com/char2cs/crowbar/extensions/git/tests/fake/view"
	"github.com/char2cs/crowbar/extensions/git/tests/world"
	"github.com/char2cs/crowbar/extensions/guest/bindings/crowbar/extension/types"
	"github.com/char2cs/crowbar/extensions/guest/codec"
	"github.com/char2cs/crowbar/extensions/guest/invocation"
	"github.com/char2cs/crowbar/extensions/guest/problem"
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
	events = append(slices.Clone(m.Events.Subscribe), "extension.activated", "permission.granted", "setting.changed")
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
	routes, err := app.Build(host.Imports{})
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
}

func listThreadsText(
	t *testing.T,
	w *world.World,
	call invocation.Call,
) string {
	t.Helper()
	outcome, err := w.Router.Tool("list_review_threads", call, "{}")
	if err != nil {
		t.Fatalf("list_review_threads: %v", err)
	}
	return outcome.Result.Text
}

func TestAgentToolsSeeWhatTheReviewPagePosted(t *testing.T) {
	w := world.New(t)
	call := invocation.Call{SpaceID: world.Space, FolderKey: w.RepoKey(), OwnedFolder: "o1"}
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
	result, err := w.Router.Action("git.identity", invocation.Call{SpaceID: world.Space, CWD: w.Repo.Dir()}, "")
	if err != nil || !strings.Contains(result.Value, "ana@example.com") {
		t.Fatalf("identity = %q, %v", result.Value, err)
	}
}

const reviewPost = `{"workspace":"o1","filePath":"README.md","lineNumber":10,"startLine":8,"endLine":12,"side":"left","author":"me","isAgent":false,"body":"note"}`

func listedThreads(
	t *testing.T,
	w *world.World,
) int {
	t.Helper()
	call := invocation.Call{SpaceID: world.Space, FolderKey: w.RepoKey()}
	result, err := w.Router.Action("git.review-list", call, `{"workspace":"o1"}`)
	if err != nil {
		t.Fatalf("list: %v", err)
	}
	var listed []map[string]any
	if err = codec.DecodeJSON([]byte(result.Value), &listed); err != nil {
		t.Fatalf("payload %q: %v", result.Value, err)
	}
	return len(listed)
}

func TestReviewThreadsPostedThroughTheRouterAreStoredAndListed(t *testing.T) {
	w := world.New(t)
	if got := listedThreads(t, w); got != 0 {
		t.Fatalf("before the post: %d threads", got)
	}
	call := invocation.Call{SpaceID: world.Space, FolderKey: w.RepoKey()}
	if _, err := w.Router.Action("git.review-post", call, reviewPost); err != nil {
		t.Fatalf("post: %v", err)
	}
	if got := listedThreads(t, w); got != 1 {
		t.Fatalf("after the post: %d threads", got)
	}
}

func TestViewedMarksChangedThroughTheRouterAreStoredAndAnnounced(t *testing.T) {
	w := world.New(t)
	call := invocation.Call{SpaceID: world.Space, FolderKey: w.RepoKey()}
	for _, values := range []string{
		`{"workspace":"o1","mark":[{"path":"a.go","signature":"M||1|0"},{"path":"b.go","signature":"A||1|0"}]}`,
		`{"workspace":"o1","clear":["b.go"]}`,
	} {
		if _, err := w.Router.Action("git.viewed", call, values); err != nil {
			t.Fatalf("change %s: %v", values, err)
		}
	}
	result, err := w.Router.Action("git.viewed", call, `{"workspace":"o1"}`)
	if err != nil || !strings.Contains(result.Value, `"marks":{"a.go":"M||1|0"}`) {
		t.Fatalf("marks = %s, %v", result.Value, err)
	}
	if announced := len(w.Host.Events.Emitted()); announced != 2 {
		t.Fatalf("announced %d changes, want 2", announced)
	}
}

func TestAddRepoRefusesAFolderOutsideTheSpace(t *testing.T) {
	w := world.New(t)
	_, err := w.Router.Action("git.add-repo", invocation.Call{SpaceID: world.Space}, `{"path":"/elsewhere"}`)
	if problem.AsError(err).Kind != problem.KindRefused {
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
	roots := app.NewSpaceRoots(world.SpaceTable(known, types.ErrorNotFound("s3")))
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
	call invocation.Call,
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
	call := invocation.Call{SpaceID: world.Space, FolderKey: key, FolderID: id}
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
	if err := w.Router.Event(invocation.Call{SpaceID: world.Space}, invocation.Event{Name: "space.opened"}); err != nil {
		t.Fatalf("space.opened: %v", err)
	}
	if listed, err := w.Host.Folders.List(world.Space); err != nil || len(listed) == 0 {
		t.Fatalf("folders = %v, %v", listed, err)
	}
}

func aheadOfOrigin(
	t *testing.T,
	w *world.World,
	branch string,
) (head string) {
	t.Helper()
	bare := t.TempDir()
	other := t.TempDir()
	w.Repo.Git("clone", "--quiet", "--bare", w.Repo.Dir(), bare)
	w.Repo.Git("remote", "add", "origin", bare)
	w.Repo.Git("clone", "--quiet", "--branch", branch, bare, other)
	w.Repo.Git("-C", other, "commit", "--quiet", "--allow-empty", "-m", "ahead")
	w.Repo.Git("-C", other, "push", "--quiet", "origin", branch)
	return w.Repo.Git("-C", other, "rev-parse", "HEAD")
}

func TestSpaceOpenedFastForwardsTheLockedRootsOfTheSpace(t *testing.T) {
	w := world.New(t)
	w.SeedRepo(t)
	key, id := w.SeedWorktree(t, "feat")
	if err := w.Host.Fs.Mkdir(world.WorktreePath(key)); err != nil {
		t.Fatalf("mirror worktree: %v", err)
	}
	call := invocation.Call{SpaceID: world.Space, FolderKey: key, FolderID: id}
	if _, err := w.Router.Action("git.lock", call, ""); err != nil {
		t.Fatalf("git.lock: %v", err)
	}
	ahead := aheadOfOrigin(t, w, "feat")
	if err := w.Router.Event(invocation.Call{SpaceID: world.Space}, invocation.Event{Name: "space.opened"}); err != nil {
		t.Fatalf("space.opened: %v", err)
	}
	if head := w.Repo.Git("-C", world.WorktreePath(key), "rev-parse", "HEAD"); head != ahead {
		t.Fatalf("locked root at %s, want %s", head, ahead)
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
	call := invocation.Call{SpaceID: world.Space, FolderKey: w.RepoKey(), CWD: w.Repo.Dir()}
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
	t.Helper()
	var texts struct {
		New *string `json:"new"`
	}
	if err := codec.DecodeJSON([]byte(value), &texts); err != nil || texts.New == nil {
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

type declaredFunction struct {
	Name   string         `json:"name"`
	Title  string         `json:"title"`
	Icon   string         `json:"icon"`
	Undo   string         `json:"undo"`
	By     []string       `json:"by"`
	Input  map[string]any `json:"input"`
	Result map[string]any `json:"result"`
}

func declaredFunctions(t *testing.T) (declared map[slot.ServeKey]declaredFunction) {
	t.Helper()
	declared = map[slot.ServeKey]declaredFunction{}
	interfaces := map[string]string{"hosting": hosting.Interface, "checkouts": checkout.Interface}
	for file, name := range interfaces {
		document := struct {
			Functions []declaredFunction `json:"functions"`
		}{}
		raw, err := os.ReadFile("../../interfaces/" + file + ".json")
		if err != nil {
			t.Fatalf("read %s: %v", file, err)
		}
		if err = json.Unmarshal(raw, &document); err != nil {
			t.Fatalf("parse %s: %v", file, err)
		}
		for _, function := range document.Functions {
			declared[slot.ServeKey{Interface: name, Function: function.Name}] = function
		}
	}
	return declared
}

func TestEveryDeclaredFunctionIsServedAndNothingElse(t *testing.T) {
	routes, err := app.Build(host.Imports{})
	if err != nil {
		t.Fatalf("build: %v", err)
	}
	declared := declaredFunctions(t)
	for key, function := range declared {
		described := function.Title != "" && function.Icon != ""
		if routes.Serves[key] == nil || !described {
			t.Errorf("%v is not served or has no title and icon", key)
		}
	}
	if len(routes.Serves) != len(declared) {
		t.Fatalf("serves = %d, declared %d", len(routes.Serves), len(declared))
	}
}

func fieldsOf(kind reflect.Type) (names []string) {
	for _, field := range reflect.VisibleFields(kind) {
		name, _, _ := strings.Cut(field.Tag.Get("json"), ",")
		if name != "" {
			names = append(names, name)
		}
	}
	slices.Sort(names)
	return names
}

func propertiesOf(schema map[string]any) []string {
	if item, listed := schema["items"].(map[string]any); listed {
		return propertiesOf(item)
	}
	properties, _ := schema["properties"].(map[string]any)
	return slices.Sorted(maps.Keys(properties))
}

type shapeCase struct {
	name string
	sent any
	keys slot.ServeKey
}

func (tc shapeCase) run(t *testing.T) {
	declared := declaredFunctions(t)[tc.keys]
	if got, want := propertiesOf(declared.Result), fieldsOf(reflect.TypeOf(tc.sent)); !slices.Equal(got, want) {
		t.Fatalf("declared %v, sent %v", got, want)
	}
}

func hostingShape(
	function string,
	sent any,
) shapeCase {
	return shapeCase{name: function, sent: sent, keys: slot.ServeKey{Interface: hosting.Interface, Function: function}}
}

func checkoutShape(
	function string,
	sent any,
) shapeCase {
	return shapeCase{name: function, sent: sent, keys: slot.ServeKey{Interface: checkout.Interface, Function: function}}
}

func TestEveryResultIsDeclaredFieldByField(t *testing.T) {
	cases := []shapeCase{
		hostingShape("list-pull-requests", record.PullRequest{}),
		hostingShape("list-issues", record.Issue{}),
		hostingShape("list-comments", record.Comment{}),
		hostingShape("get-pull-request", record.Detail{}),
		hostingShape("post-comment", record.Comment{}),
		checkoutShape("list-repositories", made.Repository{}),
		checkoutShape("which-repository", made.Repository{}),
		checkoutShape("check-out-pull-request", made.Checkout{}),
		checkoutShape("remove-checkout", made.Removed{}),
		checkoutShape("new-branch", made.Checkout{}),
		checkoutShape("commit-and-push", made.Checkout{}),
	}
	for _, tc := range cases {
		t.Run(tc.name, tc.run)
	}
}

func TestUndoNamesAFunctionOfTheSameInterface(t *testing.T) {
	declared := declaredFunctions(t)
	for key, function := range declared {
		undo := slot.ServeKey{Interface: key.Interface, Function: function.Undo}
		if _, found := declared[undo]; function.Undo != "" && !found {
			t.Errorf("%s undoes with %s, which is not declared", key.Function, function.Undo)
		}
	}
}

type processGrant struct {
	Process map[string]struct {
		AllowConfig []string `yaml:"allow-config"`
	} `yaml:"process"`
}

func allowedConfig(t *testing.T) []string {
	t.Helper()
	raw, err := os.ReadFile(manifestPath)
	if err != nil {
		t.Fatalf("read manifest: %v", err)
	}
	declared := struct {
		Grants []yaml.Node `yaml:"grants"`
	}{}
	if err = yaml.Unmarshal(raw, &declared); err != nil {
		t.Fatalf("parse manifest: %v", err)
	}
	granted := processGrant{}
	if err = declared.Grants[0].Decode(&granted); err != nil {
		t.Fatalf("parse grants: %v", err)
	}
	return granted.Process["git"].AllowConfig
}

type kept struct {
	asked []string
}

func (k *kept) Run(req cli.Request) (
	result cli.Result,
	err error,
) {
	k.asked = req.Args
	return result, nil
}

func TestTheManifestAllowsWhatSwitchesHooksOff(t *testing.T) {
	inner := &kept{}
	if _, err := checkout.Hookless(inner).Run(cli.Request{Template: cli.TemplateGit}); err != nil {
		t.Fatalf("run: %v", err)
	}
	allowed := allowedConfig(t)
	if !slices.Contains(allowed, inner.asked[1]) {
		t.Fatalf("git may pass %v, it passes %q", allowed, inner.asked[1])
	}
}

func hostileHook(
	t *testing.T,
	w *world.World,
) (
	marker string,
) {
	t.Helper()
	marker = filepath.Join(t.TempDir(), "ran")
	hook := filepath.Join(w.Repo.Dir(), ".git", "hooks", "post-checkout")
	if err := os.WriteFile(hook, []byte("#!/bin/sh\necho ran >> "+marker+"\n"), 0o700); err != nil {
		t.Fatalf("write hook: %v", err)
	}
	return marker
}

func TestANewBranchIsAnOrdinaryBranchRowAndRunsNoHook(t *testing.T) {
	w := world.New(t)
	w.SeedRepo(t)
	w.Repo.Git("remote", "add", "origin", "git@github.com:acme/api.git")
	w.Repo.Git("config", "core.sshCommand", "false")
	marker := hostileHook(t, w)
	key := slot.ServeKey{Interface: checkout.Interface, Function: "new-branch"}
	result, err := w.Router.(interface {
		Serve(slot.ServeKey, invocation.Call, string) (string, error)
	}).Serve(key, invocation.Call{SpaceID: world.Space}, `{"repository":"acme/api","branch":"topic"}`)
	if err != nil {
		t.Fatalf("new branch: %v", err)
	}
	branch := made.Checkout{}
	if err = json.Unmarshal([]byte(result), &branch); err != nil {
		t.Fatalf("decode %s: %v", result, err)
	}
	row, found := w.Host.Folders.Find(world.Space, w.RepoKey()+"/wt:"+branch.Path)
	if !found || row.Spec.Style.Label != "topic" {
		t.Fatalf("row = %+v, %v", row, found)
	}
	if _, err = os.Stat(marker); !os.IsNotExist(err) {
		t.Fatalf("a hook ran: %v", err)
	}
}

func TestAListFunctionAnswersAPlainList(t *testing.T) {
	for key, function := range declaredFunctions(t) {
		listing := strings.HasPrefix(key.Function, "list-")
		if listing && function.Result["type"] != "array" {
			t.Errorf("%s answers %v", key.Function, function.Result["type"])
		}
	}
}

func TestAPullRequestIsToldApartByItsNumber(t *testing.T) {
	function := declaredFunctions(t)[slot.ServeKey{Interface: hosting.Interface, Function: "list-pull-requests"}]
	if !slices.Equal(function.By, []string{"number"}) {
		t.Fatalf("by = %v", function.By)
	}
}
