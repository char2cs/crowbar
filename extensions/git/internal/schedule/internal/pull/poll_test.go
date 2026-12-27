package pull_test

import (
	"errors"
	"slices"
	"testing"

	"github.com/char2cs/crowbar/extensions/git/internal/schedule/internal/pull"
	"github.com/char2cs/crowbar/extensions/git/internal/schedule/pr"
	"github.com/char2cs/crowbar/extensions/git/tests/planner"
)

func poll(
	w *planner.World,
	key string,
) error {
	return pull.New(w.Deps()).Poll(planner.Space, key)
}

type pollCase struct {
	name     string
	known    map[string]pr.Record
	answer   pr.Answer
	unlocked bool
	did      []string
	kept     pr.Record
}

func (tc pollCase) run(t *testing.T) {
	w := planner.New(planner.Worktree("feat", planner.Repo))
	w.Answers["feat"], w.Unlocked = tc.answer, tc.unlocked
	if tc.known != nil {
		w.Kept = tc.known
	}
	if err := poll(w, "feat"); err != nil || !slices.Equal(w.Did, append([]string{"poll feat"}, tc.did...)) {
		t.Fatalf("did = %v, %v, want %v", w.Did, err, tc.did)
	}
	if w.Kept["feat"] != tc.kept {
		t.Fatalf("kept = %+v, want %+v", w.Kept["feat"], tc.kept)
	}
}

func TestAPollShowsTheBranchOnlyWhenSomethingIsNew(t *testing.T) {
	open, none := pr.Record{Branch: "feat", Status: pr.PullOpen}, pr.Record{Branch: "feat"}
	look := []string{"spread fs.changed feat"}
	merged := pr.Answer{Answered: true, Pull: &pr.PullRequest{Status: "merged"}}
	cases := []pollCase{
		{name: "a new pull request", answer: planner.Open("feat", ""), did: look, kept: open},
		{name: "the same pull request", known: map[string]pr.Record{"feat": open}, answer: planner.Open("feat", ""), kept: open},
		{name: "a merged one", known: map[string]pr.Record{"feat": open}, answer: merged, did: look, kept: pr.Record{Branch: "feat", Status: pr.PullMerged}},
		{name: "none yet", answer: pr.Answer{Answered: true}, kept: none},
		{name: "no answer", known: map[string]pr.Record{"feat": open}, kept: open},
		{name: "one of another branch", known: map[string]pr.Record{"feat": {Branch: "old", Status: pr.PullMerged}}, answer: pr.Answer{Answered: true}, kept: none},
		{name: "a protected branch", answer: pr.Answer{Protected: true}, did: []string{"protect feat", "spread fs.changed feat"}},
		{name: "a protected branch the user unlocked", answer: pr.Answer{Protected: true}, unlocked: true, did: []string{"protect feat"}},
	}
	for _, tc := range cases {
		t.Run(tc.name, tc.run)
	}
}

func TestALockedBranchIsNotLockedAgain(t *testing.T) {
	locked := planner.Worktree("feat", planner.Repo)
	locked.Locked = true
	w := planner.New(locked)
	w.Answers["feat"] = pr.Answer{Protected: true}
	if err := poll(w, "feat"); err != nil || !slices.Equal(w.Did, []string{"poll feat"}) {
		t.Fatalf("did = %v, %v", w.Did, err)
	}
}

func TestAPollReportsFailuresAndStillKeepsWhatItLearned(t *testing.T) {
	for _, name := range []string{"near", "poll", "protect", "load", "save", "spread", "reparent"} {
		w := planner.New(planner.Worktree("feat", planner.Repo), planner.Worktree("base", planner.Repo))
		w.Answers["feat"] = planner.Open("feat", "base")
		if name == "protect" {
			w.Answers["feat"] = pr.Answer{Answered: true, Protected: true, Pull: w.Answers["feat"].Pull}
		}
		w.Failures[name] = planner.ErrFault
		if err := poll(w, "feat"); !errors.Is(err, planner.ErrFault) {
			t.Fatalf("%s: err = %v", name, err)
		}
		learned := w.Kept["feat"].Status == pr.PullOpen
		if name == "protect" && !learned {
			t.Fatal("a refused lock lost the pull request")
		}
	}
}
