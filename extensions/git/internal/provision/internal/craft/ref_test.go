package craft_test

import (
	"errors"
	"testing"

	"github.com/char2cs/crowbar/extensions/git/internal/fake"
	"github.com/char2cs/crowbar/extensions/git/internal/provision/internal/craft"
	"github.com/char2cs/crowbar/extensions/git/tests/provisionrig"
)

type branchAtCase struct {
	name    string
	prepare func(r *provisionrig.Rig)
	want    string
	wantErr bool
}

func (tc branchAtCase) run(t *testing.T) {
	r := provisionrig.NewRig(t, fake.NewRepo(t), t.TempDir())
	tc.prepare(r)
	builder := craft.New(r.Git, nil, nil)
	branch, err := builder.BranchAt(r.Repo.Dir())
	if (err != nil) != tc.wantErr || branch != tc.want {
		t.Fatalf("branch = %q err = %v", branch, err)
	}
}

func TestBranchAt(t *testing.T) {
	cases := []branchAtCase{
		{name: "checked-out branch", prepare: func(*provisionrig.Rig) {}, want: provisionrig.MainBranch},
		{
			name:    "detached head has no branch",
			prepare: func(r *provisionrig.Rig) { r.Repo.Git("checkout", "--quiet", "--detach") },
			want:    "",
		},
		{
			name:    "git failure is wrapped",
			prepare: func(r *provisionrig.Rig) { r.Git.Failure = errors.New("no git") },
			wantErr: true,
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, tc.run)
	}
}
