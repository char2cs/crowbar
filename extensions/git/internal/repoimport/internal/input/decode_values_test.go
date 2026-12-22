package input_test

import (
	"testing"

	"github.com/char2cs/crowbar/extensions/git/internal/guest/invocation"
	"github.com/char2cs/crowbar/extensions/git/internal/guest/problem"
	"github.com/char2cs/crowbar/extensions/git/tests/importworld"
)

func TestEmptyValuesAreAcceptedWhereNothingIsRequired(t *testing.T) {
	w := importworld.NewWorld()
	w.Repo(t, "")
	err := w.Invoke(t, "git.rename", invocation.Call{FolderKey: importworld.RepoKey}, "")
	importworld.RequireGuestKind(t, err, problem.KindRefused)
}
