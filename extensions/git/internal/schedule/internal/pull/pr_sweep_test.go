package pull_test

import (
	"errors"
	"slices"
	"testing"

	"github.com/char2cs/crowbar/extensions/git/internal/schedule/internal/pull"
	"github.com/char2cs/crowbar/extensions/git/internal/schedule/pr"
	"github.com/char2cs/crowbar/extensions/git/tests/planner"
)

func TestSweepAllHandsOverEveryRepositoryAndAsksNothingItself(t *testing.T) {
	w := planner.New(planner.Worktree("feat", planner.Repo))
	if err := pull.New(w.Deps()).SweepAll(planner.Space); err != nil {
		t.Fatalf("sweep: %v", err)
	}
	if want := []string{"spread timer:pr-sweep repo"}; !slices.Equal(w.Did, want) {
		t.Fatalf("did = %v, want %v", w.Did, want)
	}
}

type sweepCase struct {
	name   string
	survey pr.Survey
	known  map[string]pr.Record
	did    []string
}

func (tc sweepCase) run(t *testing.T) {
	w := planner.New(planner.Worktree("feat", planner.Repo), planner.Worktree("side", planner.Repo))
	w.Surveyed, w.Kept = tc.survey, tc.known
	err := pull.New(w.Deps()).Sweep(planner.Space, planner.Repo)
	if want := append([]string{"survey /repo"}, tc.did...); err != nil || !slices.Equal(w.Did, want) {
		t.Fatalf("did = %v, %v, want %v", w.Did, err, want)
	}
}

func TestASweepAsksTheForgeOncePerRepository(t *testing.T) {
	feat := pr.PullRequest{Head: "feat", Status: "open"}
	open := func() map[string]pr.Record {
		return map[string]pr.Record{"feat": {Branch: "feat", Status: pr.PullOpen}, "side": {Branch: "side"}}
	}
	cases := []sweepCase{
		{name: "nothing new", survey: pr.Survey{Answered: true, Open: []pr.PullRequest{feat}}, known: open()},
		{
			name:   "a new pull request",
			survey: pr.Survey{Answered: true, Open: []pr.PullRequest{feat}},
			known:  map[string]pr.Record{"feat": {Branch: "feat"}, "side": {Branch: "side"}},
			did:    []string{"spread fs.changed feat"},
		},
		{name: "one no longer open", survey: pr.Survey{Answered: true}, known: open(), did: []string{"spread timer:pr-sweep feat"}},
		{
			name:   "branches never asked about",
			survey: pr.Survey{Answered: true},
			known:  map[string]pr.Record{"side": {Branch: "renamed", Status: pr.PullMerged}},
			did:    []string{"spread timer:pr-sweep feat,side"},
		},
		{name: "a forge that is signed out", known: map[string]pr.Record{}},
		{
			name:   "a protected branch",
			survey: pr.Survey{Protected: []string{"side"}},
			known:  map[string]pr.Record{},
			did:    []string{"protect side", "spread fs.changed side"},
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, tc.run)
	}
}

func TestASweepOfOneBranchPollsIt(t *testing.T) {
	w := planner.New(planner.Worktree("feat", planner.Repo))
	if err := pull.New(w.Deps()).Sweep(planner.Space, "feat"); err != nil || !slices.Equal(w.Did, []string{"poll feat"}) {
		t.Fatalf("did = %v, %v", w.Did, err)
	}
}

func TestASweepReportsFailures(t *testing.T) {
	for _, name := range []string{"near", "survey", "load"} {
		w := planner.New(planner.Worktree("feat", planner.Repo))
		w.Surveyed.Answered = true
		w.Failures[name] = planner.ErrFault
		if err := pull.New(w.Deps()).Sweep(planner.Space, planner.Repo); !errors.Is(err, planner.ErrFault) {
			t.Fatalf("%s: err = %v", name, err)
		}
	}
	w := planner.New()
	w.Failures["outline"] = planner.ErrFault
	if err := pull.New(w.Deps()).SweepAll(planner.Space); !errors.Is(err, planner.ErrFault) {
		t.Fatalf("outline: err = %v", err)
	}
}
