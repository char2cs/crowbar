package expect_test

import (
	"testing"

	"github.com/char2cs/crowbar/extensions/git/internal/fake/expect"
	"github.com/char2cs/crowbar/extensions/git/internal/fake/folder"
)

func TestRepoSpecIsAReadyFolderLabelledByItsKey(t *testing.T) {
	spec := expect.RepoSpec("s1", "repo:/r")
	failed := spec.SpaceID != "s1" || spec.Style.Label != "repo:/r" || spec.State.Phase != folder.PhaseReady
	if failed {
		t.Fatalf("spec = %+v", spec)
	}
}

func TestFoldersStartEmptyAndAcceptSpecs(t *testing.T) {
	folders := expect.Folders(t)
	if _, err := folders.Upsert(expect.RepoSpec("s1", "repo:/r"), expect.Revision(0)); err != nil {
		t.Fatalf("upsert: %v", err)
	}
}

func TestRevisionPointsAtItsValue(t *testing.T) {
	if got := expect.Revision(7); *got != 7 {
		t.Fatalf("revision = %d", *got)
	}
}
