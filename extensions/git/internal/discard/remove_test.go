package discard_test

import (
	"errors"
	"slices"
	"strings"
	"testing"

	"github.com/char2cs/crowbar/extensions/git/internal/checkout/note"

	"github.com/char2cs/crowbar/extensions/git/internal/discard"
	"github.com/char2cs/crowbar/extensions/git/internal/discard/fault"
	discardrequest "github.com/char2cs/crowbar/extensions/git/internal/discard/request"
	"github.com/char2cs/crowbar/extensions/git/internal/discard/risk"
	discardtree "github.com/char2cs/crowbar/extensions/git/internal/discard/tree"
	"github.com/char2cs/crowbar/extensions/guest/invocation"
	"github.com/char2cs/crowbar/extensions/guest/problem"
)

func (tc repoCase) runSpace(t *testing.T) {
	w := newWorld()
	tc.setup(w)
	err := w.service().Remove(tc.request)
	requireOutcome(t, err, tc.wantErr)
	requireCalls(t, w.calls, tc.wantCalls)
	requireQueries(t, w.queries, tc.wantRisks)
}

func spaceRisks() []risk.Query {
	return append(repoRisks(), risk.Query{Repo: "/q", Worktree: "/crowbar/q1"})
}

func TestRemoveSumsWorkAtRiskOverEveryRepoBeforeStoppingAnything(t *testing.T) {
	cases := []repoCase{
		{
			name:      "nothing at risk removes the repo, deleting working threads too",
			setup:     func(w *world) { seedRepo(w); w.seed(bKey, discardtree.Thread{ID: "t-b", Running: true}) },
			request:   repoRequest(repoKey, discardrequest.ConsentKeep),
			wantCalls: repoRemoval(),
			wantRisks: spaceRisks(),
		},
		{
			name: "work at risk in another repo refuses with its count",
			setup: func(w *world) {
				seedRepo(w)
				w.risks[riskKey("/crowbar/q1", "")] = risk.Risk{UncommittedFiles: 1}
			},
			request:   repoRequest(repoKey, discardrequest.ConsentKeep),
			wantErr:   requireWorkAtRisk("1 uncommitted file"),
			wantRisks: spaceRisks(),
		},
		{
			name: "counts add up across repos",
			setup: func(w *world) {
				atRisk(w)
				w.risks[riskKey("/crowbar/q1", "")] = risk.Risk{UnmergedCommits: 2}
			},
			request:   repoRequest(otherKey, discardrequest.ConsentKeep),
			wantErr:   requireWorkAtRisk("2 uncommitted files · 3 unmerged commits"),
			wantRisks: spaceRisks(),
		},
		{
			name: "a root whose key git cannot parse holds no repository and is nothing to tear down",
			setup: func(w *world) {
				seedRepo(w)
				w.folders = append(w.folders, discardtree.Folder{Key: "board-1", Kind: discardtree.KindUser})
			},
			request: repoRequest("board-1", discardrequest.ConsentKeep),
		},
		{
			name:    "a busy folder of the Space refuses with nothing removed",
			setup:   busy(otherWtKey),
			request: repoRequest(repoKey, discardrequest.ConsentKeep),
			wantErr: requireType[fault.BusyError],
		},
		{
			name:    "consent to lose work removes only the called repo with no check",
			setup:   func(w *world) { seedRepo(w); atRisk(w) },
			request: repoRequest(otherKey, discardrequest.ConsentDiscard),
			wantCalls: []string{
				"worktree.force /crowbar/q1",
				"folder.remove wt:q1",
				"folder.remove repo:/q",
			},
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, tc.runSpace)
	}
}

type removeActionCase struct {
	name      string
	id        string
	consent   invocation.Consent
	wantErr   bool
	wantCalls []string
}

func (tc removeActionCase) run(t *testing.T) {
	w := newWorld()
	atRisk(w)
	_, err := invoke(t, w, tc.id, invocation.Call{FolderKey: repoKey, Consent: tc.consent}, ``)
	if (err != nil) != tc.wantErr {
		t.Fatalf("err = %v, wantErr %v", err, tc.wantErr)
	}
	for _, want := range tc.wantCalls {
		if !slices.Contains(w.calls, want) {
			t.Fatalf("calls %v lack %q", w.calls, want)
		}
	}
}

func TestRemoveActionsPassTheConsentThrough(t *testing.T) {
	cases := []removeActionCase{
		{name: "remove under keep refuses work at risk", id: discard.ActionRemove, consent: invocation.ConsentKeep, wantErr: true},
		{name: "remove-done under keep refuses work at risk", id: discard.ActionRemoveDone, consent: invocation.ConsentKeep, wantErr: true},
		{
			name:      "remove-done with delete anyway removes the repo",
			id:        discard.ActionRemoveDone,
			consent:   invocation.ConsentDiscard,
			wantCalls: []string{"folder.remove repo:/r"},
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, tc.run)
	}
}

type repoCase struct {
	name      string
	setup     func(*world)
	request   discardrequest.RepoRequest
	wantCalls []string
	wantErr   func(*testing.T, error)
	wantRisks []risk.Query
}

func repoRequest(
	key string,
	consent discardrequest.Consent,
) discardrequest.RepoRequest {
	return discardrequest.RepoRequest{Space: space, Key: key, Consent: consent}
}

func seedRepo(w *world) {
	seedSubtree(w)
	w.seed(repoKey, discardtree.Thread{ID: "t-r"})
}

func failingRepo(call string) func(*world) {
	return func(w *world) {
		seedRepo(w)
		w.failures[call] = errBoom
	}
}

func repoRisks() []risk.Query {
	return []risk.Query{
		{Repo: "/r", Worktree: "/crowbar/b"},
		{Repo: "/r", Worktree: "/crowbar/c"},
		{Repo: "/r", Worktree: "/crowbar/l"},
		{Repo: "/r", Worktree: "/crowbar/a"},
		{Repo: "/r", Worktree: "/crowbar/d"},
	}
}

func repoRemoval() []string {
	return []string{
		"worktree.force /crowbar/b",
		"thread.delete t-b",
		"folder.remove wt:b",
		"worktree.force /crowbar/c",
		"thread.delete t-c",
		"folder.remove wt:c",
		"worktree.force /crowbar/l",
		"folder.remove wt:l",
		"thread.delete t-p",
		"folder.remove ph:p",
		"worktree.force /crowbar/a",
		"thread.delete t-a",
		"folder.remove wt:a",
		"worktree.force /crowbar/d",
		"reattach /r main",
		"folder.remove wt:d",
		"thread.delete t-r",
		"folder.remove repo:/r",
	}
}

func TestRemoveDoneRemovesEveryWorktreeAndTheRepoRow(t *testing.T) {
	cases := []repoCase{
		{
			name:      "every worktree goes, locked ones too, then the repo row",
			setup:     seedRepo,
			request:   repoRequest(repoKey, discardrequest.ConsentKeep),
			wantCalls: repoRemoval(),
			wantRisks: repoRisks(),
		},
		{
			name:      "consent to lose work skips the check",
			setup:     func(w *world) { seedRepo(w); atRisk(w) },
			request:   repoRequest(repoKey, discardrequest.ConsentDiscard),
			wantCalls: repoRemoval(),
		},
		{
			name:      "an absent consent checks like keep",
			setup:     func(w *world) { seedRepo(w); atRisk(w) },
			request:   repoRequest(repoKey, ""),
			wantErr:   requireWorkAtRisk("2 uncommitted files · 1 unmerged commit"),
			wantRisks: repoRisks(),
		},
		{
			name:    "a working thread in the repo row",
			setup:   running(repoKey),
			request: repoRequest(repoKey, discardrequest.ConsentKeep),
			wantErr: requireIs(fault.ErrWorking),
		},
		{
			name:    "a working thread in a worktree",
			setup:   running(cKey),
			request: repoRequest(repoKey, discardrequest.ConsentDiscard),
			wantErr: requireIs(fault.ErrWorking),
		},
		{
			name:    "a busy worktree",
			setup:   busy(defaultKey),
			request: repoRequest(repoKey, discardrequest.ConsentDiscard),
			wantErr: requireType[fault.BusyError],
		},
		{
			name:    "an unknown row",
			setup:   nothing,
			request: repoRequest("repo:/none", discardrequest.ConsentKeep),
			wantErr: requireType[fault.NotFoundError],
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, tc.run)
	}
}

func (tc repoCase) run(t *testing.T) {
	t.Helper()
	w := newWorld()
	tc.setup(w)
	err := w.service().RemoveDone(tc.request)
	requireOutcome(t, err, tc.wantErr)
	requireCalls(t, w.calls, tc.wantCalls)
	requireQueries(t, w.queries, tc.wantRisks)
}

func TestRemoveDoneStopsWhenTheRepoRowCannotBeCleared(t *testing.T) {
	cases := []repoCase{
		{
			name:      "a thread that cannot be deleted",
			setup:     failingRepo("thread.delete t-r"),
			request:   repoRequest(repoKey, discardrequest.ConsentDiscard),
			wantErr:   requireIs(errBoom),
			wantCalls: append(repoRemoval()[:len(repoRemoval())-2], "thread.delete t-r"),
		},
		{
			name:      "the repo row that cannot be removed",
			setup:     failingRepo("folder.remove repo:/r"),
			request:   repoRequest(repoKey, discardrequest.ConsentDiscard),
			wantErr:   requireIs(errBoom),
			wantCalls: repoRemoval(),
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, tc.run)
	}
}

func TestRemoveDoneKeepsWhatCouldNotBeRemovedAndSaysWhy(t *testing.T) {
	w := newWorld()
	seedRepo(w)
	w.edit(lockedKey, func(folder *discardtree.Folder) { folder.Label = "release" })
	w.failures["worktree.force /crowbar/l"] = errors.New("worktree remove: exit 128: fatal: it is locked")
	err := w.service().RemoveDone(repoRequest(repoKey, discardrequest.ConsentDiscard))
	if got := problem.AsError(err).Message; got != "Could not remove release: Git could not finish this. Crowbar's log says why." {
		t.Fatalf("shown = %q", got)
	}
	requireCalls(t, w.calls, repoRemoval()[:7])
}

func TestRemoveDoneRefusesRowsThatAreNotRepositories(t *testing.T) {
	tc := repoCase{
		name:    "a worktree row",
		setup:   nothing,
		request: repoRequest(aKey, discardrequest.ConsentKeep),
		wantErr: requireType[fault.RefusedError],
	}
	tc.run(t)
}

func TestRemoveFailsOnAnUnreadableDefaultBranch(t *testing.T) {
	cases := []repoCase{
		{
			name:    "an unreadable default branch",
			setup:   failing("default-branch"),
			request: repoRequest(repoKey, discardrequest.ConsentKeep),
			wantErr: requireIs(errBoom),
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, tc.runSpace)
	}
}

func TestDiscardReparentsKeptLockedDescendantsBeforeRemoving(t *testing.T) {
	cases := []discardCase{
		{
			name:    "the kept row takes the discarded row's parent",
			setup:   nothing,
			request: withConsent(request(aKey), discardrequest.ConsentDiscard),
			wantCalls: []string{
				"folder.reparent wt:l repo:/r",
				"worktree.force /crowbar/b",
				"folder.remove wt:b",
				"worktree.force /crowbar/c",
				"folder.remove wt:c",
				"folder.remove ph:p",
				"worktree.force /crowbar/a",
				"folder.remove wt:a",
			},
		},
		{
			name:      "a row that cannot be reparented stops before anything is removed",
			setup:     failing("folder.reparent wt:l repo:/r"),
			request:   withConsent(request(aKey), discardrequest.ConsentDiscard),
			wantErr:   requireIs(errBoom),
			wantCalls: []string{"folder.reparent wt:l repo:/r"},
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, tc.run)
	}
}

func reviewed(w *world) {
	seedRepo(w)
	w.held = []note.Note{{Path: "/crowbar/pr-1", Root: "/r", Branch: "feat", Detached: true}, {Path: "/crowbar/pr-9", Root: "/q", Detached: true}}
}

func TestDeletingARepositoryRemovesItsCheckouts(t *testing.T) {
	w := newWorld()
	reviewed(w)
	err := w.service().Remove(repoRequest(repoKey, discardrequest.ConsentDiscard))
	requireOutcome(t, err, nil)
	if !slices.Contains(w.calls, "checkout.drop /crowbar/pr-1") || slices.Contains(w.calls, "checkout.drop /crowbar/pr-9") {
		t.Fatalf("calls = %v", w.calls)
	}
}

func TestUncommittedWorkInACheckoutStopsTheDelete(t *testing.T) {
	w := newWorld()
	reviewed(w)
	w.risks[riskKey("/crowbar/pr-1", "")] = risk.Risk{UncommittedFiles: 2}
	err := w.service().Remove(repoRequest(repoKey, discardrequest.ConsentKeep))
	requireWorkAtRisk("2 uncommitted files")(t, err)
	if slices.ContainsFunc(w.calls, func(call string) bool { return strings.HasPrefix(call, "checkout.drop") }) {
		t.Fatalf("calls = %v", w.calls)
	}
}

func TestDiscardingARowForgetsTheNoteOfItsCheckout(t *testing.T) {
	w := newWorld()
	seedRepo(w)
	w.held = []note.Note{{Path: "/crowbar/a", Root: "/r"}}
	err := w.service().Discard(discardrequest.Request{Space: "s", Key: aKey, Consent: discardrequest.ConsentDiscard})
	requireOutcome(t, err, nil)
	if !slices.ContainsFunc(w.calls, func(call string) bool { return strings.HasPrefix(call, "checkout.forget ") }) {
		t.Fatalf("calls = %v", w.calls)
	}
}
