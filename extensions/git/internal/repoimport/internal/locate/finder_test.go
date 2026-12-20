package locate_test

import (
	"testing"

	"github.com/char2cs/crowbar/extensions/git/internal/repoimport/internal/emblem"
	"github.com/char2cs/crowbar/extensions/git/internal/repoimport/internal/rig"
)

func TestOnlyARepoFolderCanBeRenamedOrRestyled(t *testing.T) {
	emoji := "🚀"
	keys := []string{rig.RepoKey + "/wt:/x", "repo:/work/none", "other"}
	for _, key := range keys {
		w := rig.NewWorld()
		w.Repo(t, "")
		renamed := w.Renamer().Rename(rig.Space, key, "Shop")
		restyled := w.IconChanger().ChangeIcon(rig.Space, key, emblem.IconChange{Icon: &emoji})
		rig.RequireRefusal(t, renamed, "no such repository in this Space")
		rig.RequireRefusal(t, restyled, "no such repository in this Space")
	}
}
