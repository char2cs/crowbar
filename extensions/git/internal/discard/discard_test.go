package discard_test

import (
	"errors"
	"testing"

	"github.com/char2cs/crowbar/extensions/git/internal/discard"
)

type errorCheck func(
	t *testing.T,
	err error,
)

var errBoom = errors.New("boom")

type discardCase struct {
	name      string
	setup     func(*world)
	request   discard.Request
	wantCalls []string
	wantErr   func(*testing.T, error)
	wantRisks []discard.RiskQuery
	wantWarn  bool
}

func request(key string) discard.Request {
	return discard.Request{Space: space, Key: key}
}

func withConsent(
	req discard.Request,
	consent discard.Consent,
) discard.Request {
	req.Consent = consent
	return req
}

func seedSubtree(w *world) {
	w.seed(aKey, discard.Thread{ID: "t-a"})
	w.seed(bKey, discard.Thread{ID: "t-b"})
	w.seed(cKey, discard.Thread{ID: "t-c"})
	w.seed(holderKey, discard.Thread{ID: "t-p"})
}

func nothing(*world) {}

func atRisk(w *world) {
	w.risks[riskKey("/crowbar/b", "")] = discard.Risk{UncommittedFiles: 2}
	w.risks[riskKey("/crowbar/a", "")] = discard.Risk{UnmergedCommits: 1}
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
		if got := requireError[discard.WorkAtRiskError](t, err).Total().Summary(); got != want {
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

func bQuery() discard.RiskQuery {
	return discard.RiskQuery{Repo: "/r", Worktree: "/crowbar/b", Forced: true}
}

func subtreeQueries() []discard.RiskQuery {
	return []discard.RiskQuery{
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
			wantRisks: []discard.RiskQuery{bQuery()},
		},
		{
			name:      "consent to lose work skips the check and the operation",
			setup:     atRisk,
			request:   withConsent(request(bKey), discard.ConsentDiscard),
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
			wantRisks: []discard.RiskQuery{bQuery()},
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
