package world_test

import (
	"testing"

	"github.com/char2cs/crowbar/extensions/git/internal/ignore/internal/fake/world"
)

func TestPatternCaseRunSyncsTheCheckout(t *testing.T) {
	world.PatternCase{
		Name:     "no ignore files",
		Checkout: world.Repo(),
		Want:     []string{"!/.git/", "!/.git/**"},
	}.Run(t)
}
