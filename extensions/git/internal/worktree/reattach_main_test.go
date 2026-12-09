package worktree_test

import "testing"

type reattachCase struct {
	name       string
	prepare    func(r *rig)
	branch     string
	wantBranch string
}

func (c reattachCase) run(t *testing.T) {
	r := newRig(t)
	c.prepare(r)
	r.service.ReattachMain(r.repo.Dir(), c.branch)
	requireEqual(t, r.branchOf(r.repo.Dir()), c.wantBranch)
}

func TestReattachMain(t *testing.T) {
	cases := []reattachCase{
		{
			name:       "a main checkout detached at the branch tip is switched back",
			prepare:    func(r *rig) { r.git("switch", "--quiet", "--detach") },
			branch:     mainBranch,
			wantBranch: mainBranch,
		},
		{
			name:       "a main checkout on a branch is left alone",
			prepare:    func(r *rig) { r.git("switch", "--quiet", "-c", "other") },
			branch:     mainBranch,
			wantBranch: "other",
		},
		{
			name: "a main checkout detached elsewhere is left alone",
			prepare: func(r *rig) {
				r.git("switch", "--quiet", "--detach")
				r.commit("moved")
			},
			branch:     mainBranch,
			wantBranch: "HEAD",
		},
		{
			name:       "a branch that does not exist is ignored",
			prepare:    func(r *rig) { r.git("switch", "--quiet", "--detach") },
			branch:     "gone",
			wantBranch: "HEAD",
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, tc.run)
	}
}

func TestReattachMainOutsideARepositoryDoesNothing(t *testing.T) {
	r := newRig(t)
	r.service.ReattachMain(t.TempDir(), mainBranch)
	requireEqual(t, r.log.messages, []string(nil))
}
