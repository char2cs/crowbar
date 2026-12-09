package repoimport_test

import (
	"testing"

	"github.com/char2cs/crowbar/extensions/git/internal/repoimport"
)

func TestOnlyARepoFolderCanBeRenamedOrRestyled(t *testing.T) {
	emoji := "🚀"
	keys := []string{repoKey + "/wt:/x", "repo:/work/none", "other"}
	for _, key := range keys {
		w := newWorld()
		w.repo(t, "")
		renamed := w.service().Rename(space, key, "Shop")
		restyled := w.service().ChangeIcon(space, key, repoimport.IconChange{Icon: &emoji})
		requireRefusal(t, renamed, "no such repository in this Space")
		requireRefusal(t, restyled, "no such repository in this Space")
	}
}
