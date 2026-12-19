package locate_test

import (
	"testing"

	"github.com/char2cs/crowbar/extensions/git/internal/repoimport/emblem"
	"github.com/char2cs/crowbar/extensions/git/internal/repoimport/internal/fixture/rootfix"
)

func TestOnlyARepoFolderCanBeRenamedOrRestyled(t *testing.T) {
	emoji := "🚀"
	keys := []string{rootfix.RepoKey + "/wt:/x", "repo:/work/none", "other"}
	for _, key := range keys {
		w := rootfix.NewWorld()
		w.Repo(t, "")
		renamed := w.Service().Rename(rootfix.Space, key, "Shop")
		restyled := w.Service().ChangeIcon(rootfix.Space, key, emblem.IconChange{Icon: &emoji})
		rootfix.RequireRefusal(t, renamed, "no such repository in this Space")
		rootfix.RequireRefusal(t, restyled, "no such repository in this Space")
	}
}
