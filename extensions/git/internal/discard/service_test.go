package discard_test

import (
	"errors"
	"fmt"
	"slices"
	"strings"
	"testing"

	"github.com/char2cs/crowbar/extensions/git/internal/cli"
	"github.com/char2cs/crowbar/extensions/git/internal/discard"
	"github.com/char2cs/crowbar/extensions/git/internal/discard/fault"
	"github.com/char2cs/crowbar/extensions/git/internal/discard/port"
	discardrequest "github.com/char2cs/crowbar/extensions/git/internal/discard/request"
	"github.com/char2cs/crowbar/extensions/git/internal/discard/risk"
	discardtree "github.com/char2cs/crowbar/extensions/git/internal/discard/tree"
	"github.com/char2cs/crowbar/extensions/git/internal/guest"
)

const (
	space       = "space-1"
	repoKey     = "repo:/r"
	otherKey    = "repo:/q"
	aKey        = "wt:a"
	bKey        = "wt:b"
	cKey        = "wt:c"
	lockedKey   = "wt:l"
	holderKey   = "ph:p"
	userKey     = "user:u"
	defaultKey  = "wt:d"
	otherWtKey  = "wt:q1"
	checkedJSON = `{"kind":"discard","checked":true}`
)

type world struct {
	folders  []discardtree.Folder
	threads  map[string][]discardtree.Thread
	risks    map[string]risk.Risk
	queries  []risk.RiskQuery
	calls    []string
	warns    []string
	failures map[string]error
	gitExit  int
}

func newWorld() *world {
	return &world{
		threads:  map[string][]discardtree.Thread{},
		risks:    map[string]risk.Risk{},
		failures: map[string]error{},
		folders:  tree(),
	}
}

func tree() []discardtree.Folder {
	return []discardtree.Folder{
		{Key: repoKey, Kind: discardtree.KindRepo, Root: "/r", Path: "/r", Branch: "main"},
		worktreeFolder(aKey, repoKey, "/crowbar/a", "feat/a"),
		worktreeFolder(bKey, aKey, "/crowbar/b", "feat/b"),
		lockedFolder(lockedKey, aKey, "/crowbar/l", "protected"),
		worktreeFolder(cKey, lockedKey, "/crowbar/c", "feat/c"),
		{Key: holderKey, Parent: aKey, Kind: discardtree.KindPlaceholder, Root: "/r", Branch: "feat/p"},
		{Key: userKey, Parent: aKey, Kind: discardtree.KindUser},
		worktreeFolder(defaultKey, repoKey, "/crowbar/d", "main"),
		{Key: otherKey, Kind: discardtree.KindRepo, Root: "/q", Path: "/q", Branch: "main"},
		{Key: otherWtKey, Parent: otherKey, Kind: discardtree.KindWorktree, Root: "/q", Path: "/crowbar/q1", Branch: "feat/q"},
	}
}

func worktreeFolder(
	key string,
	parent string,
	path string,
	branch string,
) discardtree.Folder {
	return discardtree.Folder{Key: key, Parent: parent, Kind: discardtree.KindWorktree, Root: "/r", Path: path, Branch: branch}
}

func lockedFolder(
	key string,
	parent string,
	path string,
	branch string,
) discardtree.Folder {
	folder := worktreeFolder(key, parent, path, branch)
	folder.Locked = true
	return folder
}

func (w *world) service() *discard.Service {
	return discard.New(discard.Deps{
		Folders:    foldersFake{world: w},
		Threads:    threadsFake{world: w},
		Worktrees:  worktreesFake{world: w},
		Ownership:  w,
		Risks:      w,
		Repos:      w,
		Operations: w,
		Git:        w,
		Logger:     w,
	})
}

func (w *world) edit(
	key string,
	change func(*discardtree.Folder),
) {
	index := slices.IndexFunc(w.folders, func(folder discardtree.Folder) bool {
		return folder.Key == key
	})
	change(&w.folders[index])
}

func (w *world) record(call string) error {
	w.calls = append(w.calls, call)
	return w.failures[call]
}

type foldersFake struct {
	world *world
}

func (f foldersFake) List(space string) (
	folders []discardtree.Folder,
	err error,
) {
	return slices.Clone(f.world.folders), f.world.failures["folders.list"]
}

func (f foldersFake) Reparent(
	space string,
	key string,
	parent string,
) error {
	return f.world.record("folder.reparent " + key + " " + parent)
}

func (f foldersFake) Remove(
	space string,
	key string,
) error {
	return f.world.record("folder.remove " + key)
}

type threadsFake struct {
	world *world
}

func (t threadsFake) List(folder string) (
	threads []discardtree.Thread,
	err error,
) {
	return t.world.threads[folder], t.world.failures["threads.list "+folder]
}

func (t threadsFake) Delete(id string) error {
	return t.world.record("thread.delete " + id)
}

type worktreesFake struct {
	world *world
}

func (t worktreesFake) Remove(
	repo string,
	path string,
) {
	t.world.calls = append(t.world.calls, "worktree.remove "+path)
}

func (t worktreesFake) ForceRemove(
	repo string,
	path string,
) {
	t.world.calls = append(t.world.calls, "worktree.force "+path)
}

func (t worktreesFake) ReattachMain(
	repo string,
	branch string,
) {
	t.world.calls = append(t.world.calls, "reattach "+repo+" "+branch)
}

func (w *world) Owns(path string) bool {
	return strings.HasPrefix(path, "/crowbar/")
}

func (w *world) Assess(query risk.RiskQuery) (
	risk risk.Risk,
	err error,
) {
	w.queries = append(w.queries, query)
	return w.risks[riskKey(query.Worktree, query.DropBranch)], w.failures["risks"]
}

func riskKey(
	worktree string,
	drop string,
) string {
	return worktree + "|" + drop
}

func (w *world) DefaultBranch(root string) (
	branch string,
	err error,
) {
	return "main", w.failures["default-branch"]
}

func (w *world) Start(
	kind string,
	label string,
	folder string,
) (
	operation port.Operation,
	err error,
) {
	err = w.record("operation.start " + kind + " " + folder)
	return operationFake{world: w}, err
}

func (w *world) Run(
	dir string,
	args ...string,
) (
	result cli.Result,
	err error,
) {
	err = w.record("git " + dir + " " + strings.Join(args, " "))
	return cli.Result{ExitCode: w.gitExit}, err
}

func (w *world) Warn(message string) {
	w.warns = append(w.warns, message)
}

func (w *world) seed(
	folder string,
	threads ...discardtree.Thread,
) {
	w.threads[folder] = threads
}

type operationFake struct {
	world *world
}

func (o operationFake) SaveState(state string) {
	o.world.calls = append(o.world.calls, "operation.save "+state)
}

func (o operationFake) Finish(failure error) error {
	outcome := "ok"
	if failure != nil {
		outcome = "failed"
	}
	return o.world.record("operation.finish " + outcome)
}

func requireCalls(
	t *testing.T,
	got []string,
	want []string,
) {
	t.Helper()
	if !slices.Equal(got, want) {
		t.Fatalf("calls:\n got  %s\n want %s", fmt.Sprint(got), fmt.Sprint(want))
	}
}

func requireError[E error](
	t *testing.T,
	err error,
) (target E) {
	t.Helper()
	if !errors.As(err, &target) {
		t.Fatalf("error = %v, want %T", err, target)
	}
	return target
}

func requireQueries(
	t *testing.T,
	got []risk.RiskQuery,
	want []risk.RiskQuery,
) {
	t.Helper()
	if !slices.Equal(got, want) {
		t.Fatalf("risk queries:\n got  %+v\n want %+v", got, want)
	}
}

type actionErrorCase struct {
	name  string
	id    string
	key   string
	setup func(*world)
	kind  guest.ErrorKind
	text  string
}

func (tc actionErrorCase) run(t *testing.T) {
	w := newWorld()
	tc.setup(w)
	_, err := invoke(t, w, tc.id, guest.Call{FolderKey: tc.key}, `{}`)
	requireKind(t, err, tc.kind)
	if message := guest.AsError(err).Message; !strings.HasPrefix(message, tc.text) {
		t.Fatalf("message = %q, want prefix %q", message, tc.text)
	}
}

func TestActionErrorsReachTheEngineAsGuestKinds(t *testing.T) {
	cases := []actionErrorCase{
		{
			name:  "work at risk carries the reason and the counts",
			id:    discard.ActionDiscard,
			key:   aKey,
			setup: atRisk,
			kind:  guest.KindRefused,
			text:  "work-at-risk 2 uncommitted files · 1 unmerged commit",
		},
		{
			name:  "a working chat",
			id:    discard.ActionDiscard,
			key:   aKey,
			setup: func(w *world) { w.seed(bKey, discardtree.Thread{ID: "t", Running: true}) },
			kind:  guest.KindRefused,
			text:  "a chat in here",
		},
		{
			name:  "a busy folder",
			id:    discard.ActionDiscard,
			key:   aKey,
			setup: func(w *world) { w.edit(bKey, func(folder *discardtree.Folder) { folder.Busy = true }) },
			kind:  guest.KindRefused,
			text:  "Something in here is busy",
		},
		{
			name:  "a missing row",
			id:    discard.ActionFolderLabel,
			key:   "wt:none",
			setup: nothing,
			kind:  guest.KindNotFound,
			text:  "discard: no such row",
		},
		{
			name:  "any other failure",
			id:    discard.ActionDiscard,
			key:   aKey,
			setup: func(w *world) { w.failures["folders.list"] = errBoom },
			kind:  guest.KindFailed,
			text:  "",
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, tc.run)
	}
}

func labelled(
	key string,
	label string,
) func(*world) {
	return func(w *world) {
		seedCounts(w)
		w.edit(key, func(f *discardtree.Folder) { f.Label = label })
	}
}

type answerCase struct {
	name    string
	setup   func(*world)
	request discardrequest.CountRequest
	want    risk.Answer
	wantErr func(*testing.T, error)
}

func TestAnswerCarriesTheFolderAndItsCounts(t *testing.T) {
	cases := []answerCase{
		{
			name:    "a non-default branch with its tip counted when the box is ticked",
			setup:   labelled(aKey, "feat/a"),
			request: discardrequest.CountRequest{Space: space, Key: aKey, DropBranch: true},
			want:    risk.Answer{Label: "feat/a", Branch: "feat/a", UncommittedFiles: 3, UnmergedCommits: 4},
		},
		{
			name:    "the default branch",
			setup:   labelled(defaultKey, "main"),
			request: discardrequest.CountRequest{Space: space, Key: defaultKey},
			want:    risk.Answer{Label: "main", Branch: "main", DefaultBranch: true, UnmergedCommits: 5},
		},
		{
			name:    "a repo with several worktrees sums its keep-branch count",
			setup:   labelled(repoKey, "crowbar"),
			request: discardrequest.CountRequest{Space: space, Key: repoKey},
			want:    risk.Answer{Label: "crowbar", Branch: "main", DefaultBranch: true, UncommittedFiles: 10, UnmergedCommits: 6},
		},
		{
			name:    "a placeholder has nothing at risk",
			setup:   seedCounts,
			request: discardrequest.CountRequest{Space: space, Key: holderKey},
			want:    risk.Answer{Branch: "feat/p"},
		},
		{
			name:    "an unknown row",
			setup:   nothing,
			request: discardrequest.CountRequest{Space: space, Key: "wt:none"},
			wantErr: requireType[fault.NotFoundError],
		},
		{
			name:    "a failing default branch read",
			setup:   failing("default-branch"),
			request: discardrequest.CountRequest{Space: space, Key: bKey},
			wantErr: requireIs(errBoom),
		},
		{
			name:    "a failing assessment",
			setup:   failing("risks"),
			request: discardrequest.CountRequest{Space: space, Key: bKey},
			wantErr: requireIs(errBoom),
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, tc.run)
	}
}

func (tc answerCase) run(t *testing.T) {
	w := newWorld()
	tc.setup(w)
	got, err := w.service().Answer(tc.request)
	requireOutcome(t, err, tc.wantErr)
	if got != tc.want {
		t.Fatalf("answer = %+v, want %+v", got, tc.want)
	}
}

func TestDiscardResumesWithTheCheckedStateOnly(t *testing.T) {
	cases := []discardCase{
		{
			name:  "a resume holding the checked state removes without checking again",
			setup: atRisk,
			request: discardrequest.Request{
				Space: space, Key: bKey, Consent: discardrequest.ConsentKeep, RetryState: checkedJSON,
			},
			wantCalls: removeB(),
		},
		{
			name:  "a resume with unreadable state checks again",
			setup: atRisk,
			request: discardrequest.Request{
				Space: space, Key: bKey, Consent: discardrequest.ConsentKeep, RetryState: "{",
			},
			wantErr:   requireWorkAtRisk("2 uncommitted files"),
			wantRisks: []risk.RiskQuery{bQuery()},
		},
		{
			name:  "state that is not checked checks again",
			setup: atRisk,
			request: discardrequest.Request{
				Space: space, Key: bKey, RetryState: `{"checked":false}`,
			},
			wantErr:   requireWorkAtRisk("2 uncommitted files"),
			wantRisks: []risk.RiskQuery{bQuery()},
		},
		{
			name:  "state of another kind checks again",
			setup: atRisk,
			request: discardrequest.Request{
				Space: space, Key: bKey, RetryState: `{"kind":"integrate","checked":true}`,
			},
			wantErr:   requireWorkAtRisk("2 uncommitted files"),
			wantRisks: []risk.RiskQuery{bQuery()},
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, tc.run)
	}
}

func TestDiscardRefusesRowsThatCannotBeDiscarded(t *testing.T) {
	cases := []discardCase{
		{name: "a repository row", setup: nothing, request: request(repoKey), wantErr: requireType[fault.RefusedError]},
		{name: "a locked row", setup: nothing, request: request(lockedKey), wantErr: requireType[fault.RefusedError]},
		{name: "an unknown row", setup: nothing, request: request("wt:none"), wantErr: requireType[fault.NotFoundError]},
	}
	for _, tc := range cases {
		t.Run(tc.name, tc.run)
	}
}

func TestRequestConsentDecidesWhetherTheCheckRuns(t *testing.T) {
	cases := []discardCase{
		{
			name:      "an absent consent checks like keep",
			setup:     atRisk,
			request:   request(bKey),
			wantErr:   requireWorkAtRisk("2 uncommitted files"),
			wantRisks: []risk.RiskQuery{bQuery()},
		},
		{
			name:      "keep checks",
			setup:     atRisk,
			request:   withConsent(request(bKey), discardrequest.ConsentKeep),
			wantErr:   requireWorkAtRisk("2 uncommitted files"),
			wantRisks: []risk.RiskQuery{bQuery()},
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, tc.run)
	}
}

func TestDiscardTearsDownEachRowByItsKind(t *testing.T) {
	cases := []discardCase{
		{
			name:    "a ticked box drops only the discarded branch, after its worktree",
			setup:   nothing,
			request: discardrequest.Request{Space: space, Key: bKey, DropBranch: true},
			wantCalls: []string{
				"operation.start git.discard wt:b",
				"operation.save " + checkedJSON,
				"folder.remove wt:b",
				"worktree.force /crowbar/b",
				"git /r branch -D feat/b",
				"operation.finish ok",
			},
			wantRisks: []risk.RiskQuery{{Repo: "/r", Worktree: "/crowbar/b", Forced: true, DropBranch: "feat/b"}},
		},
		{
			name:    "a default-branch worktree re-attaches the main checkout and never drops",
			setup:   nothing,
			request: discardrequest.Request{Space: space, Key: defaultKey, DropBranch: true},
			wantCalls: []string{
				"operation.start git.discard wt:d",
				"operation.save " + checkedJSON,
				"folder.remove wt:d",
				"worktree.force /crowbar/d",
				"reattach /r main",
				"operation.finish ok",
			},
			wantRisks: []risk.RiskQuery{{Repo: "/r", Worktree: "/crowbar/d", Forced: true}},
		},
		{
			name:    "a placeholder with no path is records only",
			setup:   func(w *world) { w.seed(holderKey, discardtree.Thread{ID: "t-p"}) },
			request: request(holderKey),
			wantCalls: []string{
				"thread.delete t-p",
				"folder.remove ph:p",
			},
		},
		{
			name: "a checkout git did not create is left and never counted",
			setup: func(w *world) {
				w.edit(bKey, func(folder *discardtree.Folder) { folder.Path = "/home/me/own" })
			},
			request: request(bKey),
			wantCalls: []string{
				"folder.remove wt:b",
				"worktree.remove /home/me/own",
			},
		},
		{
			name:    "a failed branch delete is logged and the discard goes on",
			setup:   func(w *world) { w.gitExit = 1 },
			request: discardrequest.Request{Space: space, Key: bKey, DropBranch: true},
			wantCalls: []string{
				"operation.start git.discard wt:b",
				"operation.save " + checkedJSON,
				"folder.remove wt:b",
				"worktree.force /crowbar/b",
				"git /r branch -D feat/b",
				"operation.finish ok",
			},
			wantRisks: []risk.RiskQuery{{Repo: "/r", Worktree: "/crowbar/b", Forced: true, DropBranch: "feat/b"}},
			wantWarn:  true,
		},
		{
			name:    "an unreadable default branch",
			setup:   failing("default-branch"),
			request: request(aKey),
			wantErr: requireIs(errBoom),
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, tc.run)
	}
}

func TestMalformedValuesAreInvalid(t *testing.T) {
	for _, id := range []string{discard.ActionDiscard, discard.ActionWorkAtRisk, discard.ActionFolderLabel} {
		t.Run(id, func(t *testing.T) {
			_, err := invoke(t, newWorld(), id, guest.Call{FolderKey: aKey}, `{`)
			requireKind(t, err, guest.KindInvalid)
		})
	}
}

func TestDiscardWalksTheSubtreeDepthFirstKeepingLockedDescendants(t *testing.T) {
	cases := []discardCase{
		{
			name:    "children before parents, locked rows kept and re-parented first",
			setup:   seedSubtree,
			request: request(aKey),
			wantCalls: []string{
				"operation.start git.discard wt:a",
				"operation.save " + checkedJSON,
				"folder.reparent wt:l repo:/r",
				"thread.delete t-b",
				"folder.remove wt:b",
				"worktree.force /crowbar/b",
				"thread.delete t-c",
				"folder.remove wt:c",
				"worktree.force /crowbar/c",
				"thread.delete t-p",
				"folder.remove ph:p",
				"thread.delete t-a",
				"folder.remove wt:a",
				"worktree.force /crowbar/a",
				"operation.finish ok",
			},
			wantRisks: subtreeQueries(),
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, tc.run)
	}
}
