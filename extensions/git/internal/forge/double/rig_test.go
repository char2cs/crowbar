package double_test

import (
	"testing"

	"github.com/char2cs/crowbar/extensions/git/internal/forge/double"
	"github.com/char2cs/crowbar/extensions/git/internal/forge/run"
)

type rigSignedInCase struct {
	name       string
	signIn     func(*double.Rig)
	wantRemote string
	authCall   run.Call
}

func (tc rigSignedInCase) run(t *testing.T) {
	rig := double.NewRig()
	tc.signIn(rig)
	remote, err := rig.Exec.Run(run.Call{Tool: "git", Args: []string{"remote", "get-url", "origin"}})
	if err != nil || remote.Stdout != tc.wantRemote {
		t.Fatalf("remote = %+v, %v", remote, err)
	}
	if auth, err := rig.Exec.Run(tc.authCall); err != nil || auth.ExitCode != 0 {
		t.Fatalf("auth = %+v, %v", auth, err)
	}
	failed := rig.Forge == nil || rig.Clock == nil || rig.Debug == nil
	if failed {
		t.Fatalf("rig is not fully wired: %+v", rig)
	}
}

func TestRigSignedIn(t *testing.T) {
	tests := []rigSignedInCase{
		{
			name:       "github",
			signIn:     (*double.Rig).GithubSignedIn,
			wantRemote: double.GithubURL + "\n",
			authCall:   run.Call{Tool: "gh", Args: []string{"auth", "status"}},
		},
		{
			name:       "gitlab",
			signIn:     (*double.Rig).GitlabSignedIn,
			wantRemote: double.GitlabURL + "\n",
			authCall:   run.Call{Tool: "glab", Args: []string{"auth", "status"}},
		},
	}
	for _, tc := range tests {
		t.Run(tc.name, tc.run)
	}
}
