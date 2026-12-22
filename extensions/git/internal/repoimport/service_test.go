package repoimport_test

import (
	"testing"

	"github.com/char2cs/crowbar/extensions/git/tests/importworld"
)

func TestNewServesAnImportedRepo(t *testing.T) {
	w := importworld.NewWorld()
	w.Repo(t, "")
	if got := w.Get(importworld.RepoKey).Spec.Style.Label; got != "app" {
		t.Fatalf("label = %q", got)
	}
}
