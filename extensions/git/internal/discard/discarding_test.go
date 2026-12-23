package discard_test

import (
	"errors"
	"fmt"
	"slices"
	"testing"

	"github.com/char2cs/crowbar/extensions/git/internal/discard"
	"github.com/char2cs/crowbar/extensions/git/internal/discard/fault"
	discardrequest "github.com/char2cs/crowbar/extensions/git/internal/discard/request"
	"github.com/char2cs/crowbar/extensions/git/internal/discard/risk"
	discardtree "github.com/char2cs/crowbar/extensions/git/internal/discard/tree"
	"github.com/char2cs/crowbar/extensions/git/internal/guest/invocation"
	"github.com/char2cs/crowbar/extensions/git/internal/guest/problem"
)

type errorCheck func(
	t *testing.T,
	err error,
)

var errBoom = errors.New("boom")

type discardCase struct {
	name      string
	setup     func(*world)
	request   discardrequest.Request
	wantCalls []string
	wantErr   func(*testing.T, error)
	wantRisks []risk.Query
	wantWarn  bool
}

func request(key string) discardrequest.Request {
	return discardrequest.Request{Space: space, Key: key}
}

func withConsent(
	req discardrequest.Request,
	consent discardrequest.Consent,
) discardrequest.Request {
	req.Consent = consent
	return req
}

func seedSubtree(w *world) {
	w.seed(aKey, discardtree.Thread{ID: "t-a"})
	w.seed(bKey, discardtree.Thread{ID: "t-b"})
	w.seed(cKey, discardtree.Thread{ID: "t-c"})
	w.seed(holderKey, discardtree.Thread{ID: "t-p"})
}

func nothing(*world) {}

func atRisk(w *world) {
	w.risks[riskKey("/crowbar/b", "")] = risk.Risk{UncommittedFiles: 2}
	w.risks[riskKey("/crowbar/a", "")] = risk.Risk{UnmergedCommits: 1}
}

func failing(call string) func(*world) {
	return func(w *world) {
		seedSubtree(w)
		w.failures[call] = errBoom
	}
}

func requireWorkAtRisk(
	want string,
) (
	check errorCheck,
) {
	return func(
		t *testing.T,
		err error,
	) {
		t.Helper()
		if got := requireError[fault.WorkAtRiskError](t, err).Total().Summary(); got != want {
			t.Fatalf("risk = %q, want %q", got, want)
		}
	}
}

func requireType[E error](
	t *testing.T,
	err error,
) {
	t.Helper()
	requireError[E](t, err)
}

func requireIs(
	want error,
) (
	check errorCheck,
) {
	return func(
		t *testing.T,
		err error,
	) {
		t.Helper()
		if !errors.Is(err, want) {
			t.Fatalf("error = %v, want %v", err, want)
		}
	}
}

func requireOutcome(
	t *testing.T,
	err error,
	want func(*testing.T, error),
) {
	t.Helper()
	if want == nil && err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if want != nil {
		want(t, err)
	}
}

func bQuery() risk.Query {
	return risk.Query{Repo: "/r", Worktree: "/crowbar/b", Forced: true}
}

func subtreeQueries() []risk.Query {
	return []risk.Query{
		bQuery(),
		{Repo: "/r", Worktree: "/crowbar/c", Forced: true},
		{Repo: "/r", Worktree: "/crowbar/a", Forced: true},
	}
}

func removeB() []string {
	return []string{"worktree.force /crowbar/b", "folder.remove wt:b"}
}

func checkedB() []string {
	calls := []string{"operation.start git.discard wt:b", "operation.save " + checkedJSON}
	return append(calls, append(removeB(), "operation.finish ok")...)
}

func TestDiscardChecksOnceThenRemovesUnderAnOperation(t *testing.T) {
	cases := []discardCase{
		{
			name:      "nothing at risk saves the check, removes, and finishes",
			setup:     nothing,
			request:   request(bKey),
			wantCalls: checkedB(),
			wantRisks: []risk.Query{bQuery()},
		},
		{
			name:      "consent to lose work skips the check and the operation",
			setup:     atRisk,
			request:   withConsent(request(bKey), discardrequest.ConsentDiscard),
			wantCalls: removeB(),
		},
		{
			name:    "an operation that cannot start refuses before removing",
			setup:   failing("operation.start git.discard wt:a"),
			request: request(aKey),
			wantErr: requireIs(errBoom),
			wantCalls: []string{
				"operation.start git.discard wt:a",
			},
			wantRisks: subtreeQueries(),
		},
		{
			name: "an operation that cannot finish is logged",
			setup: func(w *world) {
				w.failures["operation.finish ok"] = errBoom
			},
			request:   request(bKey),
			wantCalls: checkedB(),
			wantRisks: []risk.Query{bQuery()},
			wantWarn:  true,
		},
		{
			name:    "a failed removal finishes the operation as failed",
			setup:   failing("thread.delete t-b"),
			request: request(aKey),
			wantErr: requireIs(errBoom),
			wantCalls: []string{
				"operation.start git.discard wt:a",
				"operation.save " + checkedJSON,
				"folder.reparent wt:l repo:/r",
				"thread.delete t-b",
				"operation.finish failed",
			},
			wantRisks: subtreeQueries(),
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, tc.run)
	}
}

func (tc discardCase) run(t *testing.T) {
	w := newWorld()
	tc.setup(w)
	err := w.service().Discard(tc.request)
	requireOutcome(t, err, tc.wantErr)
	requireCalls(t, w.calls, tc.wantCalls)
	requireQueries(t, w.queries, tc.wantRisks)
	if got := len(w.warns) > 0; got != tc.wantWarn {
		t.Fatalf("warned = %v (%v), want %v", got, w.warns, tc.wantWarn)
	}
}

type discardActionCase struct {
	name      string
	id        string
	call      invocation.Call
	values    string
	wantCalls []string
	wantErr   bool
}

func (tc discardActionCase) run(t *testing.T) {
	w := newWorld()
	atRisk(w)
	tc.call.FolderKey = aKey
	_, err := invoke(t, w, tc.id, tc.call, tc.values)
	if (err != nil) != tc.wantErr {
		t.Fatalf("err = %v, wantErr %v", err, tc.wantErr)
	}
	for _, want := range tc.wantCalls {
		if !slices.Contains(w.calls, want) {
			t.Fatalf("calls %v lack %q", w.calls, want)
		}
	}
}

func TestDiscardActionsReachDiscardWithConsentRetryStateAndBranchChoice(t *testing.T) {
	cases := []discardActionCase{
		{
			name:    "the hold run refuses work at risk under keep",
			id:      discard.ActionDiscard,
			call:    invocation.Call{Consent: invocation.ConsentKeep},
			values:  `{}`,
			wantErr: true,
		},
		{
			name:      "delete anyway removes it and ticks the branch",
			id:        discard.ActionDiscardDone,
			call:      invocation.Call{Consent: invocation.ConsentDiscard},
			values:    `{"dropBranch":true}`,
			wantCalls: []string{"folder.remove wt:a", "git /r branch -D feat/a"},
		},
		{
			name:      "a checked retry state removes without checking again",
			id:        discard.ActionDiscard,
			call:      invocation.Call{Consent: invocation.ConsentKeep, RetryState: checkedJSON},
			wantCalls: []string{"folder.remove wt:a"},
		},
		{
			name:      "the owned folder wins over the call folder",
			id:        discard.ActionDiscardDone,
			call:      invocation.Call{Consent: invocation.ConsentDiscard, OwnedFolder: bKey},
			values:    `{}`,
			wantCalls: []string{"folder.remove wt:b"},
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, tc.run)
	}
}

type retryActionCase struct {
	name      string
	call      invocation.Call
	values    string
	wantKind  problem.ErrorKind
	wantCalls []string
}

func (tc retryActionCase) run(t *testing.T) {
	w := newWorld()
	atRisk(w)
	tc.call.SpaceID = space
	_, err := w.service().Retry(tc.call, tc.values)
	if tc.wantKind == "" && err != nil {
		t.Fatalf("unexpected %v", err)
	}
	if tc.wantKind != "" {
		requireKind(t, err, tc.wantKind)
	}
	for _, want := range tc.wantCalls {
		if !slices.Contains(w.calls, want) {
			t.Fatalf("calls %v lack %q", w.calls, want)
		}
	}
}

func TestRetryDiscardsTheFolderTheRetryNamesWithoutCheckingAgain(t *testing.T) {
	cases := []retryActionCase{
		{
			name:      "a checked state removes the retried folder",
			call:      invocation.Call{RetryOf: aKey, Consent: invocation.ConsentKeep, RetryState: checkedJSON},
			values:    `{}`,
			wantCalls: []string{"folder.remove wt:a"},
		},
		{
			name:      "the branch choice survives the retry",
			call:      invocation.Call{RetryOf: aKey, RetryState: checkedJSON},
			values:    `{"dropBranch":true}`,
			wantCalls: []string{"folder.remove wt:a", "git /r branch -D feat/a"},
		},
		{
			name:     "a retry without a folder is invalid",
			call:     invocation.Call{RetryState: checkedJSON},
			wantKind: problem.KindInvalid,
		},
		{
			name:     "unreadable values are invalid",
			call:     invocation.Call{RetryOf: aKey, RetryState: checkedJSON},
			values:   "{",
			wantKind: problem.KindInvalid,
		},
		{
			name:     "an unchecked state still refuses work at risk",
			call:     invocation.Call{RetryOf: aKey, Consent: invocation.ConsentKeep},
			values:   `{}`,
			wantKind: problem.KindRefused,
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, tc.run)
	}
}

func running(folder string) func(*world) {
	return func(w *world) {
		seedSubtree(w)
		w.seed(folder, discardtree.Thread{ID: "t-run", Running: true})
	}
}

func busy(key string) func(*world) {
	return func(w *world) {
		w.edit(key, func(folder *discardtree.Folder) { folder.Busy = true })
	}
}

func TestDiscardRefusesWhileWorkingOrBusyBeforeTheRiskCheck(t *testing.T) {
	cases := []discardCase{
		{
			name:    "a working thread in a descendant",
			setup:   running(cKey),
			request: request(aKey),
			wantErr: requireIs(fault.ErrWorking),
		},
		{
			name:    "a working thread in a kept locked descendant",
			setup:   running(lockedKey),
			request: request(aKey),
			wantErr: requireIs(fault.ErrWorking),
		},
		{
			name:    "a busy descendant",
			setup:   busy(bKey),
			request: request(aKey),
			wantErr: requireType[fault.BusyError],
		},
		{
			name: "working wins over busy and busy over work at risk",
			setup: func(w *world) {
				atRisk(w)
				busy(bKey)(w)
				w.seed(aKey, discardtree.Thread{ID: "t-run", Running: true})
			},
			request: request(aKey),
			wantErr: requireIs(fault.ErrWorking),
		},
		{
			name:    "busy wins over work at risk",
			setup:   func(w *world) { atRisk(w); busy(bKey)(w) },
			request: request(aKey),
			wantErr: requireType[fault.BusyError],
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, tc.run)
	}
}

func TestDiscardStopsAtTheFirstFailedTearDownStep(t *testing.T) {
	cases := []discardCase{
		{
			name:    "a row that cannot be removed",
			setup:   failing("folder.remove wt:b"),
			request: withConsent(request(aKey), discardrequest.ConsentDiscard),
			wantErr: requireIs(errBoom),
			wantCalls: []string{
				"folder.reparent wt:l repo:/r",
				"thread.delete t-b",
				"worktree.force /crowbar/b",
				"folder.remove wt:b",
			},
		},
		{
			name:    "a row whose threads cannot be listed",
			setup:   failing("threads.list " + bKey),
			request: request(aKey),
			wantErr: requireIs(errBoom),
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, tc.run)
	}
}

func TestDiscardFailsWhenTheRowsCannotBeListed(t *testing.T) {
	cases := []discardCase{
		{name: "listing", setup: failing("folders.list"), request: request(aKey), wantErr: requireIs(errBoom)},
	}
	for _, tc := range cases {
		t.Run(tc.name, tc.run)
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
			wantRisks: []risk.Query{bQuery()},
		},
		{
			name:  "state that is not checked checks again",
			setup: atRisk,
			request: discardrequest.Request{
				Space: space, Key: bKey, RetryState: `{"checked":false}`,
			},
			wantErr:   requireWorkAtRisk("2 uncommitted files"),
			wantRisks: []risk.Query{bQuery()},
		},
		{
			name:  "state of another kind checks again",
			setup: atRisk,
			request: discardrequest.Request{
				Space: space, Key: bKey, RetryState: `{"kind":"integrate","checked":true}`,
			},
			wantErr:   requireWorkAtRisk("2 uncommitted files"),
			wantRisks: []risk.Query{bQuery()},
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
			wantRisks: []risk.Query{bQuery()},
		},
		{
			name:      "keep checks",
			setup:     atRisk,
			request:   withConsent(request(bKey), discardrequest.ConsentKeep),
			wantErr:   requireWorkAtRisk("2 uncommitted files"),
			wantRisks: []risk.Query{bQuery()},
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, tc.run)
	}
}

func TestMalformedValuesAreInvalid(t *testing.T) {
	for _, id := range []string{discard.ActionDiscard, discard.ActionWorkAtRisk} {
		t.Run(id, func(t *testing.T) {
			_, err := invoke(t, newWorld(), id, invocation.Call{FolderKey: aKey}, `{`)
			requireKind(t, err, problem.KindInvalid)
		})
	}
}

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

func riskKey(
	worktree string,
	drop string,
) string {
	return worktree + "|" + drop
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
	got []risk.Query,
	want []risk.Query,
) {
	t.Helper()
	if !slices.Equal(got, want) {
		t.Fatalf("risk queries:\n got  %+v\n want %+v", got, want)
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

func TestDiscardTearsDownEachRowByItsKind(t *testing.T) {
	cases := []discardCase{
		{
			name:    "a ticked box drops only the discarded branch, after its worktree",
			setup:   nothing,
			request: discardrequest.Request{Space: space, Key: bKey, DropBranch: true},
			wantCalls: []string{
				"operation.start git.discard wt:b",
				"operation.save " + checkedJSON,
				"worktree.force /crowbar/b",
				"git /r branch -D feat/b",
				"folder.remove wt:b",
				"operation.finish ok",
			},
			wantRisks: []risk.Query{{Repo: "/r", Worktree: "/crowbar/b", Forced: true, DropBranch: "feat/b"}},
		},
		{
			name:    "a default-branch worktree re-attaches the main checkout and never drops",
			setup:   nothing,
			request: discardrequest.Request{Space: space, Key: defaultKey, DropBranch: true},
			wantCalls: []string{
				"operation.start git.discard wt:d",
				"operation.save " + checkedJSON,
				"worktree.force /crowbar/d",
				"reattach /r main",
				"folder.remove wt:d",
				"operation.finish ok",
			},
			wantRisks: []risk.Query{{Repo: "/r", Worktree: "/crowbar/d", Forced: true}},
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
				"worktree.remove /home/me/own",
				"folder.remove wt:b",
			},
		},
		{
			name:    "a failed branch delete is logged and the discard goes on",
			setup:   func(w *world) { w.gitExit = 1 },
			request: discardrequest.Request{Space: space, Key: bKey, DropBranch: true},
			wantCalls: []string{
				"operation.start git.discard wt:b",
				"operation.save " + checkedJSON,
				"worktree.force /crowbar/b",
				"git /r branch -D feat/b",
				"folder.remove wt:b",
				"operation.finish ok",
			},
			wantRisks: []risk.Query{{Repo: "/r", Worktree: "/crowbar/b", Forced: true, DropBranch: "feat/b"}},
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
				"worktree.force /crowbar/b",
				"folder.remove wt:b",
				"thread.delete t-c",
				"worktree.force /crowbar/c",
				"folder.remove wt:c",
				"thread.delete t-p",
				"folder.remove ph:p",
				"thread.delete t-a",
				"worktree.force /crowbar/a",
				"folder.remove wt:a",
				"operation.finish ok",
			},
			wantRisks: subtreeQueries(),
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, tc.run)
	}
}
