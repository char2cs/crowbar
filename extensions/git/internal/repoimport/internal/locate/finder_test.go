package locate_test

import (
	"testing"

	"github.com/char2cs/crowbar/extensions/git/internal/repoimport/emblem"
)

func TestOnlyARepoFolderCanBeRenamedOrRestyled(t *testing.T) {
	emoji := "🚀"
	keys := []string{RepoKey + "/wt:/x", "repo:/work/none", "other"}
	for _, key := range keys {
		w := NewWorld()
		w.Repo(t, "")
		renamed := w.Renamer().Rename(Space, key, "Shop")
		restyled := w.IconChanger().ChangeIcon(Space, key, emblem.IconChange{Icon: &emoji})
		RequireRefusal(t, renamed, "no such repository in this Space")
		RequireRefusal(t, restyled, "no such repository in this Space")
	}
}
