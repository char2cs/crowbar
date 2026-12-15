package worktree_test

import (
	"os"
	"testing"

	"github.com/char2cs/crowbar/extensions/git/internal/worktree"
)

func (r *rig) localFeatureBranch(message string) {
	r.git("checkout", "--quiet", "-b", featBranch)
	r.commit(message)
	r.git("checkout", "--quiet", mainBranch)
}

type trackingCase struct {
	name         string
	prepare      func(r *rig)
	wantCreated  bool
	wantDiverged bool
}

func (c trackingCase) run(t *testing.T) {
	r := newRigWithOrigin(t)
	r.pushBranch(featBranch, "remote work")
	r.git("branch", "--quiet", "-D", featBranch)
	c.prepare(r)
	originTip := r.git("rev-parse", "origin/"+featBranch)
	added, err := r.service.AddTracking(r.repo.Dir(), r.path("wt"), featBranch)
	requireNoError(t, err)
	requireEqual(t, added, worktree.Added{StartSha: originTip, CreatedBranch: c.wantCreated})
	requireEqual(t, r.branchOf(r.path("wt")), featBranch)
	requireEqual(t, r.git("rev-parse", featBranch), originTip)
	requireEqual(t, r.log.mentions("had diverged from origin"), c.wantDiverged)
}

func TestAddTrackingChecksTheBranchOutAtOriginsTip(t *testing.T) {
	cases := []trackingCase{
		{name: "no local branch creates it", prepare: func(*rig) {}, wantCreated: true},
		{
			name: "a local branch behind origin is moved forward without a warning",
			prepare: func(r *rig) {
				r.git("branch", "--quiet", featBranch, mainBranch)
			},
		},
		{
			name: "a diverged local branch is reset to origin with a warning",
			prepare: func(r *rig) {
				r.localFeatureBranch("local only")
			},
			wantDiverged: true,
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, tc.run)
	}
}

func TestAddTrackingGivesTheBranchDevelopsUpstreamConfig(t *testing.T) {
	r := newRigWithOrigin(t)
	r.pushBranch(featBranch, "remote work")
	r.git("branch", "--quiet", "-D", featBranch)
	_, err := r.service.AddTracking(r.repo.Dir(), r.path("wt"), featBranch)
	requireNoError(t, err)
	requireEqual(t, r.config("branch.feat.remote"), "origin")
	requireEqual(t, r.config("branch.feat.merge"), "refs/heads/feat")
}

type fetchFailureCase struct {
	name      string
	tracking  int
	wantError bool
	wantWarn  bool
}

func (c fetchFailureCase) run(t *testing.T) {
	runner := &scriptedRunner{reply: func(req worktree.Request) worktree.Result {
		switch req.Args[0] {
		case "fetch":
			return failReply(128, "fatal: unable to access")
		case "show-ref":
			return worktree.Result{ExitCode: c.tracking}
		case "rev-parse":
			return okReply("abc123\n")
		}
		return okReply("")
	}}
	log := &recorder{}
	_, err := worktree.New(runner, log, noRoots).AddTracking("/repo", "/wt", featBranch)
	requireEqual(t, err != nil, c.wantError)
	requireEqual(t, log.mentions("could not fetch origin branch"), c.wantWarn)
	if c.wantError {
		requireErrorContains(t, err, "fetch origin branch")
	}
}

func TestAddTrackingWhenTheFetchFails(t *testing.T) {
	cases := []fetchFailureCase{
		{name: "a cached tracking ref is used with a warning", tracking: 0, wantWarn: true},
		{name: "without a cached tracking ref it fails", tracking: 1, wantError: true},
	}
	for _, tc := range cases {
		t.Run(tc.name, tc.run)
	}
}

func TestAddTrackingPrunesStaleRegistrationsAndRetries(t *testing.T) {
	r := newRigWithOrigin(t)
	r.pushBranch(featBranch, "remote work")
	r.git("branch", "--quiet", "-D", featBranch)
	r.git("worktree", "add", "--quiet", "-b", featBranch, r.path("old"), "origin/"+featBranch)
	requireNoError(t, os.RemoveAll(r.path("old")))
	_, err := r.service.AddTracking(r.repo.Dir(), r.path("wt"), featBranch)
	requireNoError(t, err)
	requireEqual(t, r.branchOf(r.path("wt")), featBranch)
}

func TestAddTrackingOnABranchHeldByAnotherCheckoutIsBranchExists(t *testing.T) {
	r := newRigWithOrigin(t)
	r.pushBranch(featBranch, "remote work")
	r.git("branch", "--quiet", "-D", featBranch)
	r.git("worktree", "add", "--quiet", "-b", featBranch, r.path("held"), "origin/"+featBranch)
	_, err := r.service.AddTracking(r.repo.Dir(), r.path("wt"), featBranch)
	requireKind[*worktree.BranchExistsError](t, err)
}

func TestAddTrackingWithoutOriginRefFails(t *testing.T) {
	r := newRigWithOrigin(t)
	_, err := r.service.AddTracking(r.repo.Dir(), r.path("wt"), "missing")
	requireErrorContains(t, err, "fetch origin branch")
}
