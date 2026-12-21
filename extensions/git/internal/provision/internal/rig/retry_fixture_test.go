package rig_test

import (
	"strings"
	"testing"

	"github.com/char2cs/crowbar/extensions/git/internal/fake"
	"github.com/char2cs/crowbar/extensions/git/internal/provision/internal/rig"
)

func TestFailedFolderSeedsARetryableFolder(t *testing.T) {
	f := rig.FailedFolder(t, fake.NewRepo(t), t.TempDir())
	call := f.Call(f.State())
	if call.RetryOf != f.Key || !strings.Contains(call.RetryState, rig.FeatBranch) {
		t.Fatalf("call = %+v", call)
	}
	if f.R.Folder(f.Key).Spec.Key != f.Key {
		t.Fatalf("seeded folder = %+v", f.R.Folder(f.Key))
	}
}
