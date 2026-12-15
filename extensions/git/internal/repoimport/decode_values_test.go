package repoimport_test

import (
	"testing"

	"github.com/char2cs/crowbar/extensions/git/internal/guest"
)

func TestEmptyValuesAreAcceptedWhereNothingIsRequired(t *testing.T) {
	w := newWorld()
	w.repo(t, "")
	err := w.invoke(t, "git.rename", guest.Call{FolderKey: repoKey}, "")
	requireGuestKind(t, err, guest.KindRefused)
}
