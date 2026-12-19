package repoimport_test

import (
	"testing"

	"github.com/char2cs/crowbar/extensions/git/internal/repoimport/internal/rig"
)

func TestNewServesAnImportedRepo(t *testing.T) {
	w := rig.NewWorld()
	w.Repo(t, "")
	if got := w.Get(rig.RepoKey).Spec.Style.Label; got != "app" {
		t.Fatalf("label = %q", got)
	}
}
