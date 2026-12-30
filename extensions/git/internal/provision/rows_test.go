package provision_test

import (
	"path/filepath"
	"testing"

	"github.com/char2cs/crowbar/extensions/git/internal/provision"
	"github.com/char2cs/crowbar/extensions/git/tests/assertion"
	"github.com/char2cs/crowbar/extensions/git/tests/fake"
	"github.com/char2cs/crowbar/extensions/git/tests/provisionrig"
)

func TestARowIsMadeForANewBranch(t *testing.T) {
	r := provisionrig.NewRig(t, fake.NewRepo(t), t.TempDir())
	path, err := provision.NewRowMaker(r.Deps).Make("space-1", r.Repo.Dir(), "topic", "main")
	assertion.RequireEqual(t, err, nil)
	assertion.RequireEqual(t, filepath.IsAbs(path), true)
	assertion.RequireEqual(t, r.Repo.Git("-C", path, "rev-parse", "--abbrev-ref", "HEAD"), "topic")
}

func TestARowIsNotMadeForABranchThatIsThere(t *testing.T) {
	r := provisionrig.NewRig(t, fake.NewRepo(t), t.TempDir())
	r.Repo.Git("branch", "topic")
	_, err := provision.NewRowMaker(r.Deps).Make("space-1", r.Repo.Dir(), "topic", "main")
	assertion.RequireEqual(t, err != nil, true)
}
