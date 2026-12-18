package repoimport_test

import (
	"testing"

	"github.com/char2cs/crowbar/extensions/git/internal/repoimport/internal/fixture/rootfix"
)

func TestNewServesAnImportedRepo(t *testing.T) {
	w := rootfix.NewWorld()
	w.Repo(t, "")
	if got := w.Get(rootfix.RepoKey).Spec.Style.Label; got != "app" {
		t.Fatalf("label = %q", got)
	}
}
