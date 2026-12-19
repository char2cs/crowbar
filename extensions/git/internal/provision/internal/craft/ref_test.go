package craft_test

import (
	"errors"
	"testing"

	"github.com/char2cs/crowbar/extensions/git/internal/fake"
	"github.com/char2cs/crowbar/extensions/git/internal/provision/internal/craft"
	"github.com/char2cs/crowbar/extensions/git/internal/provision/internal/rig"
	"github.com/char2cs/crowbar/extensions/git/internal/provision/internal/setup"
)

func TestBranchAt(t *testing.T) {
	cases := []struct {
		name    string
		prepare func(r *rig.Rig)
		want    string
		wantErr bool
	}{
		{name: "checked-out branch", prepare: func(*rig.Rig) {}, want: rig.MainBranch},
		{
			name:    "detached head has no branch",
			prepare: func(r *rig.Rig) { r.Repo.Git("checkout", "--quiet", "--detach") },
			want:    "",
		},
		{
			name:    "git failure is wrapped",
			prepare: func(r *rig.Rig) { r.Git.Failure = errors.New("no git") },
			wantErr: true,
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			r := rig.NewRig(t, fake.NewRepo(t), t.TempDir())
			tc.prepare(r)
			builder := craft.New(setup.NewSession(setup.Deps{Git: r.Git}))
			branch, err := builder.BranchAt(r.Repo.Dir())
			if (err != nil) != tc.wantErr || branch != tc.want {
				t.Fatalf("branch = %q err = %v", branch, err)
			}
		})
	}
}
