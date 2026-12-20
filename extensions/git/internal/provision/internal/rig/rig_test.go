package rig_test

import (
	"testing"

	"github.com/char2cs/crowbar/extensions/git/internal/fake"
	"github.com/char2cs/crowbar/extensions/git/internal/provision/internal/rig"
)

func TestNewRigWiresTheProvisionService(t *testing.T) {
	r := rig.NewRig(t, fake.NewRepo(t), t.TempDir())
	failed := r.Service == nil || r.RepoKey() == "" || r.Head() == ""
	if failed {
		t.Fatal("rig not wired")
	}
	if got := r.Path("wt"); got == "" {
		t.Fatalf("path = %q", got)
	}
	if r.AddCalls() != 0 {
		t.Fatalf("add calls = %d", r.AddCalls())
	}
}
