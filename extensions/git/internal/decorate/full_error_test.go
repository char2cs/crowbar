package decorate_test

import (
	"testing"

	"github.com/char2cs/crowbar/extensions/git/internal/decorate"
	"github.com/char2cs/crowbar/extensions/git/internal/decorate/target"
)

func TestFullErrorNamesTheTarget(t *testing.T) {
	err := decorate.FullError{Target: target.Target{Kind: target.TargetFile, ID: "space-1"}}
	requireEqual(t, err.Error(), "decorate: decorations full for file space-1")
}
