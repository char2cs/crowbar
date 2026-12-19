package discard_test

import (
	"errors"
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
	wantRisks []risk.RiskQuery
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
		if got := requireError[fault.WorkAtRiskError](t, err).Total().Summary(); got != want {
			t.Fatalf("risk = %q, want %q", got, want)
		}
	}
}

func requireType[E error](
	t *testing.T,
	err error,
) {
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

func bQuery() risk.RiskQuery {
	return risk.RiskQuery{Repo: "/r", Worktree: "/crowbar/b", Forced: true}
}

func subtreeQueries() []risk.RiskQuery {
	return []risk.RiskQuery{
		bQuery(),
		{Repo: "/r", Worktree: "/crowbar/c", Forced: true},
		{Repo: "/r", Worktree: "/crowbar/a", Forced: true},
	}
}

func removeB() []string {
	return []string{"folder.remove wt:b", "worktree.force /crowbar/b"}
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
			wantRisks: []risk.RiskQuery{bQuery()},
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
			wantRisks: []risk.RiskQuery{bQuery()},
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

func TestMalformedValuesAreInvalid(t *testing.T) {
	for _, id := range []string{discard.ActionDiscard, discard.ActionWorkAtRisk, discard.ActionFolderLabel} {
		t.Run(id, func(t *testing.T) {
			_, err := invoke(t, newWorld(), id, invocation.Call{FolderKey: aKey}, `{`)
			requireKind(t, err, problem.KindInvalid)
		})
	}
}
