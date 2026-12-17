package contribution_test

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/char2cs/crowbar/api/internal/engine/extension/registry/internal/contribution"
)

func TestFolders(t *testing.T) {
	got, _ := read(t)

	assert.Equal(t, contribution.Folders{
		Owner:       true,
		Rename:      "git.rename",
		Icon:        "git.change-icon",
		IconSources: []contribution.IconSource{{ID: "forge", Label: "GitHub", Icon: "star"}},
		Remove:      "git.remove",
	}, got.Entry.Contributions.Folders)
}
