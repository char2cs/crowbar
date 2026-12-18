package icon_test

import (
	"testing"

	"github.com/stretchr/testify/assert"

	commanddetach "github.com/char2cs/crowbar/api/internal/app/repository/folder/internal/command/detach"
	"github.com/char2cs/crowbar/api/internal/app/repository/folder/internal/command/icon"
	"github.com/char2cs/crowbar/api/internal/app/repository/folder/internal/command/internal/spy"
	"github.com/char2cs/crowbar/api/internal/domain/problem"
)

func TestPutIcon_SetsTheImageReferenceAndRaisesTheRev(t *testing.T) {
	current := spy.OwnedFixture(t)
	cmd := icon.IconPut{Space: spy.TestSpace, Owner: spy.ExtensionOwner(t, "git"), ID: "repo", Image: []byte("png")}

	got := spy.Applied(t, cmd, &current)

	stored, _ := spy.TreeOf(t, got).Folder("repo")
	assert.Equal(t, icon.IconRef([]byte("png")), stored.Style.Icon)
	assert.Equal(t, uint64(2), stored.Rev)
	assert.Equal(t, current.Ignore, got.Ignore)
}

func TestPutIcon_TheSameImageChangesNothing(t *testing.T) {
	current := spy.OwnedFixture(t)
	cmd := icon.IconPut{Space: spy.TestSpace, Owner: spy.ExtensionOwner(t, "git"), ID: "repo", Image: []byte("png")}
	first := spy.Applied(t, cmd, &current)

	second := spy.Applied(t, cmd, &first)

	assert.Equal(t, first, second)
}

func TestPutIcon_ADetachedFolderStaysDetached(t *testing.T) {
	current := spy.OwnedFixture(t)
	detached := spy.Applied(t, commanddetach.DetachFolder{Space: spy.TestSpace, ID: "repo"}, &current)
	cmd := icon.IconPut{Space: spy.TestSpace, Owner: spy.ExtensionOwner(t, "git"), ID: "repo", Image: []byte("png")}

	got := spy.Applied(t, cmd, &detached)

	stored, _ := spy.TreeOf(t, got).Folder("repo")
	assert.True(t, stored.Detached)
	assert.Equal(t, icon.IconRef([]byte("png")), stored.Style.Icon)
}

func TestPutIcon_Refusals(t *testing.T) {
	current := spy.OwnedFixture(t)
	foreign := icon.IconPut{Space: spy.TestSpace, Owner: spy.ExtensionOwner(t, "flow"), ID: "repo", Image: []byte("png")}
	empty := icon.IconPut{Space: spy.TestSpace, Owner: spy.ExtensionOwner(t, "git"), ID: "repo"}

	spy.RefusedWith(t, foreign, &current, problem.Forbidden)
	spy.RefusedWith(t, empty, &current, problem.InvalidArgument)
}

func TestPutIcon_IdentifiesItsAggregateAndEvent(t *testing.T) {
	cmd := icon.IconPut{Space: spy.TestSpace}

	assert.Equal(t, spy.TestSpace, cmd.AggregateID())
	assert.Equal(t, "folder.icon-put."+spy.TestSpace, cmd.EventName())
	assert.True(t, cmd.ShouldSnapshot())
}
