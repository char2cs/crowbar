package repoimport_test

import (
	"testing"
)

func TestNewServesAnImportedRepo(t *testing.T) {
	w := NewWorld()
	w.Repo(t, "")
	if got := w.Get(RepoKey).Spec.Style.Label; got != "app" {
		t.Fatalf("label = %q", got)
	}
}
