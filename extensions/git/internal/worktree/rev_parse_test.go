package worktree_test

import "testing"

type revParseCase struct {
	name      string
	start     string
	wantFound bool
}

func (c revParseCase) run(t *testing.T) {
	r := newRig(t)
	_, err := r.service.AddBranch(r.repo.Dir(), r.path("wt"), featBranch, c.start)
	if c.wantFound {
		requireNoError(t, err)
		return
	}
	requireErrorContains(t, err, "resolve start: branch not found: "+c.start)
}

func TestStartRevisionIsResolvedBeforeTheAdd(t *testing.T) {
	cases := []revParseCase{
		{name: "a branch name", start: mainBranch, wantFound: true},
		{name: "HEAD", start: "HEAD", wantFound: true},
		{name: "an unknown ref", start: "nope"},
	}
	for _, tc := range cases {
		t.Run(tc.name, tc.run)
	}
}
