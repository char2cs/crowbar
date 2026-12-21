package fixture_test

import (
	"testing"

	"github.com/char2cs/crowbar/extensions/git/internal/fake"
	"github.com/char2cs/crowbar/extensions/git/internal/merge/internal/fake/fixture"
)

func TestNewForksTheChildBranchFromTheParent(t *testing.T) {
	f := fixture.New(t, fake.NewRepo(t))
	if got := f.In(f.Child(), "rev-parse", "--abbrev-ref", "HEAD"); got != fixture.FeatBranch {
		t.Fatalf("child branch = %q", got)
	}
	if got := f.In(f.Parent(), "rev-parse", "--abbrev-ref", "HEAD"); got != fixture.MainBranch {
		t.Fatalf("parent branch = %q", got)
	}
}
