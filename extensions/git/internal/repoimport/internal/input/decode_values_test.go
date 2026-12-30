package input_test

import (
	"testing"

	"github.com/char2cs/crowbar/extensions/git/tests/importworld"
	"github.com/char2cs/crowbar/extensions/guest/invocation"
	"github.com/char2cs/crowbar/extensions/guest/problem"
)

func TestEmptyValuesAreAcceptedWhereNothingIsRequired(t *testing.T) {
	w := importworld.NewWorld()
	w.Repo(t, "")
	err := w.Invoke(t, "git.rename", invocation.Call{FolderKey: importworld.RepoKey}, "")
	importworld.RequireGuestKind(t, err, problem.KindRefused)
}
