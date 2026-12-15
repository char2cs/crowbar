package branchimport_test

import "testing"

type tipCase struct {
	name   string
	branch string
	want   func(r *rig) string
}

func (c tipCase) run(t *testing.T) {
	r := newRig(t)
	r.repo.Git("branch", "local")
	want := c.want(r)
	got, err := r.deps.Tips.LocalTip(r.repo.Dir(), c.branch)
	if err != nil || got != want {
		t.Fatalf("tip = %q err %v, want %q", got, err, want)
	}
}

func TestTipsResolveLocalBranches(t *testing.T) {
	cases := []tipCase{
		{name: "existing branch", branch: "local", want: func(r *rig) string { return r.repo.Git("rev-parse", "local") }},
		{name: "missing branch", branch: "ghost", want: func(*rig) string { return "" }},
	}
	for _, tc := range cases {
		t.Run(tc.name, tc.run)
	}
}

func TestTipsFailOutsideARepository(t *testing.T) {
	r := newRig(t)
	if _, err := r.deps.Tips.LocalTip(t.TempDir()+"/missing", "main"); err == nil {
		t.Fatal("want an error")
	}
}
