package trial_test

import (
	"testing"

	"github.com/char2cs/crowbar/extensions/git/internal/provision/trial"
)

func TestBranchExistsErrorMessage(t *testing.T) {
	err := &trial.BranchExistsError{Branch: "feat/x"}
	RequireEqual(t, err.Error(), "branch feat/x already exists")
}
