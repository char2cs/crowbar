package command_test

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/char2cs/crowbar/api/internal/app/repository/folder/internal/command"
	"github.com/char2cs/crowbar/api/internal/domain/problem"
)

func TestPutIcon_SetsTheImageReferenceAndRaisesTheRev(t *testing.T) {
	current := ownedFixture(t)
	cmd := command.IconPut{Space: testSpace, Owner: extensionOwner(t, "git"), ID: "repo", Image: []byte("png")}

	got := applied(t, cmd, &current)

	stored, _ := treeOf(t, got).Folder("repo")
	assert.Equal(t, command.IconRef([]byte("png")), stored.Style.Icon)
	assert.Equal(t, uint64(2), stored.Rev)
	assert.Equal(t, current.Ignore, got.Ignore)
}

func TestPutIcon_TheSameImageChangesNothing(t *testing.T) {
	current := ownedFixture(t)
	cmd := command.IconPut{Space: testSpace, Owner: extensionOwner(t, "git"), ID: "repo", Image: []byte("png")}
	first := applied(t, cmd, &current)

	second := applied(t, cmd, &first)

	assert.Equal(t, first, second)
}

func TestPutIcon_ADetachedFolderStaysDetached(t *testing.T) {
	current := ownedFixture(t)
	detached := applied(t, command.DetachFolder{Space: testSpace, ID: "repo"}, &current)
	cmd := command.IconPut{Space: testSpace, Owner: extensionOwner(t, "git"), ID: "repo", Image: []byte("png")}

	got := applied(t, cmd, &detached)

	stored, _ := treeOf(t, got).Folder("repo")
	assert.True(t, stored.Detached)
	assert.Equal(t, command.IconRef([]byte("png")), stored.Style.Icon)
}

func TestPutIcon_Refusals(t *testing.T) {
	current := ownedFixture(t)
	foreign := command.IconPut{Space: testSpace, Owner: extensionOwner(t, "flow"), ID: "repo", Image: []byte("png")}
	empty := command.IconPut{Space: testSpace, Owner: extensionOwner(t, "git"), ID: "repo"}

	refusedWith(t, foreign, &current, problem.Forbidden)
	refusedWith(t, empty, &current, problem.InvalidArgument)
}

func TestPutIcon_IdentifiesItsAggregateAndEvent(t *testing.T) {
	cmd := command.IconPut{Space: testSpace}

	assert.Equal(t, testSpace, cmd.AggregateID())
	assert.Equal(t, "folder.icon-put."+testSpace, cmd.EventName())
	assert.True(t, cmd.ShouldSnapshot())
}
