package worktree_test

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/char2cs/crowbar/extensions/git/tests/fake"

	"github.com/char2cs/crowbar/extensions/git/internal/worktree"
	"github.com/char2cs/crowbar/extensions/git/internal/worktree/checkout"
	"github.com/char2cs/crowbar/extensions/git/internal/worktree/fault"
	"github.com/char2cs/crowbar/extensions/git/internal/worktree/port"
)

func TestAddBranchCutsTheBranchAtTheResolvedStart(t *testing.T) {
	r := newRig(t)
	tip := r.git("rev-parse", mainBranch)
	added, err := r.service.AddBranch(r.repo.Dir(), r.path("wt"), "feat/x", mainBranch)
	requireNoError(t, err)
	requireEqual(t, added, checkout.Added{StartSha: tip, CreatedBranch: true})
	requireEqual(t, r.branchOf(r.path("wt")), "feat/x")
	requireEqual(t, r.git("rev-parse", "feat/x"), tip)
}

func TestAddBranchOnATakenNameIsBranchExists(t *testing.T) {
	r := newRig(t)
	r.git("branch", featBranch)
	_, err := r.service.AddBranch(r.repo.Dir(), r.path("wt"), featBranch, mainBranch)
	exists := requireAs[*fault.BranchExistsError](t, err)
	requireEqual(t, exists.Branch, featBranch)
	requireErrorContains(t, err, "branch feat already exists")
	_, statErr := os.Stat(r.path("wt"))
	requireEqual(t, os.IsNotExist(statErr), true)
}

func TestAddBranchFailureOtherThanTakenStaysAGitError(t *testing.T) {
	r := newRig(t)
	_, err := r.service.AddBranch(r.repo.Dir(), r.path("wt"), "bad..name", mainBranch)
	requireKind[*fault.GitError](t, err)
}

type twinCase struct {
	name    string
	prepare func(r *rig)
}

func (c twinCase) run(t *testing.T) {
	r := newRigWithOrigin(t)
	c.prepare(r)
	for _, add := range []func() error{
		func() error {
			_, err := r.service.AddBranch(r.repo.Dir(), r.path("wt"), "Feat", mainBranch)
			return err
		},
		func() error { _, err := r.service.AddExisting(r.repo.Dir(), r.path("wt"), "Feat"); return err },
		func() error { _, err := r.service.AddTracking(r.repo.Dir(), r.path("wt"), "Feat"); return err },
	} {
		exists := requireAs[*fault.BranchExistsError](t, add())
		requireEqual(t, exists.Branch, "Feat")
		requireErrorContains(t, exists, `"feat" differs only in case`)
	}
	_, statErr := os.Stat(r.path("wt"))
	requireEqual(t, os.IsNotExist(statErr), true)
}

func TestAddingANameThatDiffersOnlyInCaseIsRefused(t *testing.T) {
	cases := []twinCase{
		{name: "a local branch", prepare: func(r *rig) { r.git("branch", featBranch) }},
		{name: "a branch on origin", prepare: func(r *rig) {
			r.pushFeature()
			r.git("branch", "--quiet", "-D", featBranch)
		}},
	}
	for _, tc := range cases {
		t.Run(tc.name, tc.run)
	}
}

func TestAnExistingNameIsNotACaseTwinOfItself(t *testing.T) {
	r := newRigWithOrigin(t)
	r.git("branch", featBranch)
	twin, err := r.service.CaseTwin(r.repo.Dir(), featBranch)
	requireNoError(t, err)
	requireEqual(t, twin, "")
}

func TestAddExistingChecksOutALocalBranch(t *testing.T) {
	r := newRig(t)
	r.git("branch", "dev")
	tip := r.git("rev-parse", "dev")
	added, err := r.service.AddExisting(r.repo.Dir(), r.path("wt"), "dev")
	requireNoError(t, err)
	requireEqual(t, added, checkout.Added{StartSha: tip})
	requireEqual(t, r.branchOf(r.path("wt")), "dev")
}

func TestAddExistingTracksOriginWhenTheBranchIsThere(t *testing.T) {
	r := newRigWithOrigin(t)
	r.pushFeature()
	r.git("branch", "--quiet", "-D", featBranch)
	originTip := r.git("rev-parse", "origin/"+featBranch)
	added, err := r.service.AddExisting(r.repo.Dir(), r.path("wt"), featBranch)
	requireNoError(t, err)
	requireEqual(t, added, checkout.Added{StartSha: originTip, CreatedBranch: true})
	requireEqual(t, r.config("branch.feat.remote"), "origin")
}

type existingCase struct {
	name    string
	prepare func(r *rig)
	wantTip string
}

func (c existingCase) run(t *testing.T) {
	r := newRigWithOrigin(t)
	r.pushFeature()
	c.prepare(r)
	want := r.git("rev-parse", c.wantTip)
	added, err := r.service.AddExisting(r.repo.Dir(), r.path("wt"), featBranch)
	requireNoError(t, err)
	requireEqual(t, added, checkout.Added{StartSha: want})
	requireEqual(t, r.branchOf(r.path("wt")), featBranch)
	requireEqual(t, r.git("rev-parse", featBranch), want)
}

func TestAddExistingNeverDropsCommitsOriginLacks(t *testing.T) {
	cases := []existingCase{
		{
			name:    "a branch ahead of origin stays where it is",
			prepare: func(r *rig) { r.commitOnFeature("unpushed") },
			wantTip: "refs/heads/" + featBranch,
		},
		{
			name: "a diverged branch stays where it is",
			prepare: func(r *rig) {
				r.git("branch", "--quiet", "-f", featBranch, mainBranch)
				r.commitOnFeature("local only")
			},
			wantTip: "refs/heads/" + featBranch,
		},
		{
			name:    "a branch behind origin moves forward",
			prepare: func(r *rig) { r.git("branch", "--quiet", "-f", featBranch, mainBranch) },
			wantTip: "refs/remotes/origin/" + featBranch,
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, tc.run)
	}
}

func (r *rig) commitOnFeature(message string) {
	r.git("checkout", "--quiet", featBranch)
	r.commit(message)
	r.git("checkout", "--quiet", mainBranch)
}

func TestAddExistingPrunesAGoneWorktreeHoldingTheBranch(t *testing.T) {
	r := newRig(t)
	r.git("worktree", "add", "--quiet", "-b", "dev", r.path("old"))
	requireNoError(t, os.RemoveAll(r.path("old")))
	_, err := r.service.AddExisting(r.repo.Dir(), r.path("wt"), "dev")
	requireNoError(t, err)
	requireEqual(t, r.branchOf(r.path("wt")), "dev")
}

func TestAddExistingRefusesABranchAnotherCheckoutHolds(t *testing.T) {
	r := newRig(t)
	_, err := r.service.AddExisting(r.repo.Dir(), r.path("wt"), mainBranch)
	requireKind[*fault.BranchExistsError](t, err)
	requireErrorContains(t, err, `worktree: add "main"`)
}

func TestAddExistingKeepsAnEmptyForkPointWhenTheTipIsUnreadable(t *testing.T) {
	runner := &scriptedRunner{reply: func(req port.Request) port.Result {
		if req.Args[0] == "rev-parse" || req.Args[0] == "show-ref" {
			return port.Result{ExitCode: 1}
		}
		return okReply("")
	}}
	log := &recorder{}
	added, err := worktree.New(runner, log, noRoots, fake.OwnedWorktrees(), fake.DiskPaths{}).AddExisting("/repo", "/wt", "dev")
	requireNoError(t, err)
	requireEqual(t, added, checkout.Added{})
	requireEqual(t, log.mentions("the fork point stays empty"), true)
}

func (r *rig) localFeatureBranch(message string) {
	r.git("checkout", "--quiet", "-b", featBranch)
	r.commit(message)
	r.git("checkout", "--quiet", mainBranch)
}

type trackingCase struct {
	name        string
	prepare     func(r *rig)
	wantTip     string
	wantCreated bool
}

func (c trackingCase) run(t *testing.T) {
	r := newRigWithOrigin(t)
	r.pushFeature()
	r.git("branch", "--quiet", "-D", featBranch)
	c.prepare(r)
	want := r.git("rev-parse", c.wantTip)
	added, err := c.add(r, r.path("wt"))
	requireNoError(t, err)
	requireEqual(t, added, checkout.Added{StartSha: want, CreatedBranch: c.wantCreated})
	requireEqual(t, r.branchOf(r.path("wt")), featBranch)
	requireEqual(t, r.git("rev-parse", featBranch), want)
	requireEqual(t, r.config("branch."+featBranch+".remote"), "origin")
	requireEqual(t, r.config("branch."+featBranch+".merge"), "refs/heads/"+featBranch)
}

func (c trackingCase) add(
	r *rig,
	path string,
) (
	added checkout.Added,
	err error,
) {
	return r.service.AddTracking(r.repo.Dir(), path, featBranch)
}

func TestAddTrackingNeverDropsCommitsOriginLacks(t *testing.T) {
	remote := "refs/remotes/origin/" + featBranch
	local := "refs/heads/" + featBranch
	cases := []trackingCase{
		{name: "no local branch creates it", prepare: func(*rig) {}, wantTip: remote, wantCreated: true},
		{
			name:    "a local branch behind origin is moved forward",
			prepare: func(r *rig) { r.git("branch", "--quiet", featBranch, mainBranch) },
			wantTip: remote,
		},
		{
			name: "a local branch ahead of origin stays where it is",
			prepare: func(r *rig) {
				r.git("branch", "--quiet", featBranch, remote)
				r.commitOnFeature("unpushed")
			},
			wantTip: local,
		},
		{
			name:    "a diverged local branch stays where it is",
			prepare: func(r *rig) { r.localFeatureBranch("local only") },
			wantTip: local,
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, tc.run)
	}
}

func TestCreateOnADivergedBranchOfOriginKeepsItsCommits(t *testing.T) {
	r := newRigWithOrigin(t)
	r.pushFeature()
	r.git("branch", "--quiet", "-D", featBranch)
	r.localFeatureBranch("local only")
	want := r.git("rev-parse", featBranch)
	added, err := r.service.Create(r.repo.Dir(), r.path("wt"), featBranch, checkout.Parent{Branch: mainBranch})
	requireNoError(t, err)
	requireEqual(t, added, checkout.Added{StartSha: want})
	requireEqual(t, r.git("-C", r.path("wt"), "rev-parse", "HEAD"), want)
}

func TestAddTrackingGivesTheBranchDevelopsUpstreamConfig(t *testing.T) {
	r := newRigWithOrigin(t)
	r.pushFeature()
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
	runner := &scriptedRunner{reply: func(req port.Request) port.Result {
		switch req.Args[0] {
		case "fetch":
			return failReply("fatal: unable to access")
		case "show-ref":
			return port.Result{ExitCode: c.tracking}
		case "rev-parse":
			return okReply("abc123\n")
		}
		return okReply("")
	}}
	log := &recorder{}
	_, err := worktree.New(runner, log, noRoots, fake.OwnedWorktrees(), fake.DiskPaths{}).AddTracking("/repo", "/wt", featBranch)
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
	r.pushFeature()
	r.git("branch", "--quiet", "-D", featBranch)
	r.git("worktree", "add", "--quiet", "-b", featBranch, r.path("old"), "origin/"+featBranch)
	requireNoError(t, os.RemoveAll(r.path("old")))
	_, err := r.service.AddTracking(r.repo.Dir(), r.path("wt"), featBranch)
	requireNoError(t, err)
	requireEqual(t, r.branchOf(r.path("wt")), featBranch)
}

func TestAddTrackingOnABranchHeldByAnotherCheckoutIsBranchExists(t *testing.T) {
	r := newRigWithOrigin(t)
	r.pushFeature()
	r.git("branch", "--quiet", "-D", featBranch)
	r.git("worktree", "add", "--quiet", "-b", featBranch, r.path("held"), "origin/"+featBranch)
	_, err := r.service.AddTracking(r.repo.Dir(), r.path("wt"), featBranch)
	requireKind[*fault.BranchExistsError](t, err)
}

func TestAddTrackingWithoutOriginRefFails(t *testing.T) {
	r := newRigWithOrigin(t)
	_, err := r.service.AddTracking(r.repo.Dir(), r.path("wt"), "missing")
	requireErrorContains(t, err, "fetch origin branch")
}

func TestCreateCutsANewBranchFromTheParent(t *testing.T) {
	r := newRig(t)
	tip := r.git("rev-parse", mainBranch)
	added, err := r.service.Create(r.repo.Dir(), r.path("wt"), "feat/new", checkout.Parent{Branch: mainBranch})
	requireNoError(t, err)
	requireEqual(t, added, checkout.Added{StartSha: tip, CreatedBranch: true})
	requireEqual(t, r.branchOf(r.path("wt")), "feat/new")
}

func TestCreateCutsFromTheOriginTipWhenTheParentIsOnOrigin(t *testing.T) {
	r := newRigWithOrigin(t)
	r.advanceOrigin("moved on")
	added, err := r.service.Create(r.repo.Dir(), r.path("wt"), "feat/new", checkout.Parent{Branch: mainBranch})
	requireNoError(t, err)
	requireEqual(t, added.StartSha, r.git("rev-parse", "origin/main"))
}

func TestCreateOnAnExistingOriginBranchChecksItOutTracking(t *testing.T) {
	r := newRigWithOrigin(t)
	r.pushFeature()
	r.git("branch", "--quiet", "-D", featBranch)
	added, err := r.service.Create(r.repo.Dir(), r.path("wt"), featBranch, checkout.Parent{Branch: mainBranch})
	requireNoError(t, err)
	requireEqual(t, added.StartSha, r.git("rev-parse", "origin/feat"))
	requireEqual(t, added.CreatedBranch, true)
	requireEqual(t, r.config("branch.feat.remote"), "origin")
	requireEqual(t, r.config("branch.feat.merge"), "refs/heads/feat")
}

func TestCreateOnATakenNameIsBranchExists(t *testing.T) {
	r := newRig(t)
	r.git("branch", featBranch)
	_, err := r.service.Create(r.repo.Dir(), r.path("wt"), featBranch, checkout.Parent{Branch: mainBranch})
	requireKind[*fault.BranchExistsError](t, err)
}

func TestCreateFreesABranchTheMainCheckoutHolds(t *testing.T) {
	r := newRigWithOrigin(t)
	r.pushFeature()
	r.git("checkout", "--quiet", featBranch)
	added, err := r.service.Create(r.repo.Dir(), r.path("wt"), featBranch, checkout.Parent{Branch: mainBranch})
	requireNoError(t, err)
	requireEqual(t, added.Detached, true)
	requireEqual(t, r.branchOf(r.path("wt")), featBranch)
	requireEqual(t, r.branchOf(r.repo.Dir()), "HEAD")
}

func TestCreateSwitchesTheMainCheckoutBackWhenTheSecondAddFails(t *testing.T) {
	r := newRigWithOrigin(t)
	r.pushFeature()
	r.git("checkout", "--quiet", featBranch)
	blocked := r.path("blocked")
	requireNoError(t, os.MkdirAll(blocked, 0o750))
	requireNoError(t, os.WriteFile(filepath.Join(blocked, "file"), []byte("x"), 0o600))
	_, err := r.service.Create(r.repo.Dir(), blocked, featBranch, checkout.Parent{Branch: mainBranch})
	requireKind[*fault.BranchExistsError](t, err)
	requireEqual(t, r.branchOf(r.repo.Dir()), featBranch)
}

func TestCreateLeavesABranchAnotherWorktreeHoldsAlone(t *testing.T) {
	r := newRigWithOrigin(t)
	r.pushFeature()
	r.git("worktree", "add", "--quiet", r.path("held"), featBranch)
	_, err := r.service.Create(r.repo.Dir(), r.path("wt"), featBranch, checkout.Parent{Branch: mainBranch})
	requireKind[*fault.BranchExistsError](t, err)
	requireEqual(t, r.branchOf(r.repo.Dir()), mainBranch)
}

func TestCreateReportsAFailingRemoteLookup(t *testing.T) {
	runner := &scriptedRunner{reply: func(port.Request) port.Result {
		return failReply("fatal: broken")
	}}
	_, err := worktree.New(runner, &recorder{}, noRoots, fake.OwnedWorktrees(), fake.DiskPaths{}).Create("/repo", "/wt", "x", checkout.Parent{Branch: "main"})
	requireErrorContains(t, err, "worktree: create:")
}

func TestAddTrackingSaysWhenItCannotCompareTheBranchWithOrigin(t *testing.T) {
	runner := &scriptedRunner{reply: func(req port.Request) port.Result {
		switch req.Args[0] {
		case "rev-list":
			return failReply("fatal: bad revision")
		case "rev-parse":
			return okReply("abc123\n")
		}
		return okReply("")
	}}
	log := &recorder{}
	added, err := worktree.New(runner, log, noRoots, fake.OwnedWorktrees(), fake.DiskPaths{}).AddTracking("/repo", "/wt", featBranch)
	requireNoError(t, err)
	requireEqual(t, added, checkout.Added{StartSha: "abc123"})
	requireEqual(t, log.mentions("could not compare feat with origin; keeping it"), true)
}

func TestAddTrackingReportsAKeptBranchThatIsAlsoBehindOrigin(t *testing.T) {
	r := newRigWithOrigin(t)
	r.pushFeature()
	r.git("branch", "--quiet", "-f", featBranch, mainBranch)
	r.commitOnFeature("local only")
	_, err := r.service.AddTracking(r.repo.Dir(), r.path("wt"), featBranch)
	requireNoError(t, err)
	requireEqual(t, r.log.messages, []string{"worktree: keeping feat as it is: 1 commit(s) origin lacks, 1 commit(s) of origin it lacks"})
}

func TestAddTrackingKeepsABranchThatIsOnlyAheadQuietly(t *testing.T) {
	r := newRigWithOrigin(t)
	r.pushFeature()
	r.commitOnFeature("unpushed")
	_, err := r.service.AddTracking(r.repo.Dir(), r.path("wt"), featBranch)
	requireNoError(t, err)
	requireEqual(t, r.log.messages, []string(nil))
}

func TestAddDetachedStandsAtACommitAndHoldsNoBranch(t *testing.T) {
	r := newRig(t)
	tip := r.git("rev-parse", mainBranch)
	requireNoError(t, r.service.AddDetached(r.repo.Dir(), r.path("one"), tip))
	requireNoError(t, r.service.AddDetached(r.repo.Dir(), r.path("two"), tip))
	requireEqual(t, r.branchOf(r.path("one")), "HEAD")
	requireKind[*fault.GitError](t, r.service.AddDetached(r.repo.Dir(), r.path("three"), "no-such-commit"))
}
