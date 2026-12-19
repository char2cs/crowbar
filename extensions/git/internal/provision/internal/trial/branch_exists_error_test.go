package trial_test

import (
	"testing"

	"github.com/char2cs/crowbar/extensions/git/internal/provision/internal/rig"
	"github.com/char2cs/crowbar/extensions/git/internal/provision/internal/trial"
)

func TestBranchExistsErrorMessage(t *testing.T) {
	err := &trial.BranchExistsError{Branch: "feat/x"}
	rig.RequireEqual(t, err.Error(), "branch feat/x already exists")
}
