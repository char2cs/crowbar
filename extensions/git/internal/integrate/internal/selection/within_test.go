package selection_test

import (
	"strings"
	"testing"

	"github.com/char2cs/crowbar/extensions/git/internal/integrate/internal/selection"
	"github.com/char2cs/crowbar/extensions/git/tests/fake"
	"github.com/char2cs/crowbar/extensions/git/tests/fake/gitport"
)

func TestASelectionReportsWhatGitRefuses(t *testing.T) {
	git := gitport.Git{Exec: fake.NewRepo(t).Process()}
	_, addingErr := selection.Adding(git, t.TempDir(), []string{"a"})
	_, leavingErr := selection.Leaving(git, t.TempDir(), []string{"a"})
	for _, err := range []error{addingErr, leavingErr} {
		if err == nil || !strings.Contains(err.Error(), "read staged files") {
			t.Fatalf("err = %v", err)
		}
	}
}
