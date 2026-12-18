package input_test

import (
	"testing"

	"github.com/char2cs/crowbar/extensions/git/internal/guest/invocation"
	"github.com/char2cs/crowbar/extensions/git/internal/guest/problem"
	"github.com/char2cs/crowbar/extensions/git/internal/repoimport/internal/fixture/adoptfix"
	"github.com/char2cs/crowbar/extensions/git/internal/repoimport/internal/fixture/rootfix"
)

func TestEmptyValuesAreAcceptedWhereNothingIsRequired(t *testing.T) {
	w := rootfix.NewWorld()
	w.Repo(t, "")
	err := w.Invoke(t, "git.rename", invocation.Call{FolderKey: rootfix.RepoKey}, "")
	adoptfix.RequireGuestKind(t, err, problem.KindRefused)
}
