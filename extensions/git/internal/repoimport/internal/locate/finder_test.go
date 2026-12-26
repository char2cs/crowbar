package locate_test

import (
	"testing"

	"github.com/char2cs/crowbar/extensions/git/internal/repoimport/emblem"
	"github.com/char2cs/crowbar/extensions/git/tests/importworld"
)

func TestOnlyARepoFolderCanBeRenamedOrRestyled(t *testing.T) {
	emoji := "🚀"
	keys := []string{importworld.RepoKey + "/wt:/x", "repo:/work/none", "other"}
	for _, key := range keys {
		w := importworld.NewWorld()
		w.Repo(t, "")
		renamed := newRenamer(w).Rename(importworld.Space, key, "Shop")
		restyled := newIconChanger(w).ChangeIcon(importworld.Space, key, emblem.IconChange{Icon: &emoji})
		RequireRefusal(t, renamed, "no such repository in this Space")
		RequireRefusal(t, restyled, "no such repository in this Space")
	}
}
