package provision_test

import (
	"testing"

	"github.com/char2cs/crowbar/extensions/git/internal/provision"
)

func TestBranchExistsErrorMessage(t *testing.T) {
	err := &provision.BranchExistsError{Branch: "feat/x"}
	requireEqual(t, err.Error(), "branch feat/x already exists")
}
