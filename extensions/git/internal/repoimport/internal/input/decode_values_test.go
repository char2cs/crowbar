package input_test

import (
	"testing"

	"github.com/char2cs/crowbar/extensions/git/internal/guest/invocation"
	"github.com/char2cs/crowbar/extensions/git/internal/guest/problem"
)

func TestEmptyValuesAreAcceptedWhereNothingIsRequired(t *testing.T) {
	w := NewWorld()
	w.Repo(t, "")
	err := w.Invoke(t, "git.rename", invocation.Call{FolderKey: RepoKey}, "")
	RequireGuestKind(t, err, problem.KindRefused)
}
