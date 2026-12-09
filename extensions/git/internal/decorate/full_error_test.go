package decorate_test

import (
	"testing"

	"github.com/char2cs/crowbar/extensions/git/internal/decorate"
)

func TestFullErrorNamesTheTarget(t *testing.T) {
	err := decorate.FullError{Target: decorate.Target{Kind: decorate.TargetFile, ID: "space-1"}}
	requireEqual(t, err.Error(), "decorate: decorations full for file space-1")
}
