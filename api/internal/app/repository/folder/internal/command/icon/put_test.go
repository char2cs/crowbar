package icon_test

import (
	"testing"

	"github.com/stretchr/testify/assert"

	commanddetach "github.com/char2cs/crowbar/api/internal/app/repository/folder/internal/command/detach"
	"github.com/char2cs/crowbar/api/internal/app/repository/folder/internal/command/icon"
	"github.com/char2cs/crowbar/api/internal/domain/problem"
)

func TestPutIcon_SetsTheImageReferenceAndRaisesTheRev(t *testing.T) {
	current := OwnedFixture(t)
	cmd := icon.Put{Space: TestSpace, Owner: ExtensionOwner(t, "git"), ID: "repo", Image: []byte("png")}

	got := Applied(t, cmd, &current)

	stored, _ := TreeOf(t, got).Folder("repo")
	assert.Equal(t, icon.Ref([]byte("png")), stored.Style.Icon)
	assert.Equal(t, uint64(2), stored.Rev)
	assert.Equal(t, current.Ignore, got.Ignore)
}

func TestPutIcon_TheSameImageChangesNothing(t *testing.T) {
	current := OwnedFixture(t)
	cmd := icon.Put{Space: TestSpace, Owner: ExtensionOwner(t, "git"), ID: "repo", Image: []byte("png")}
	first := Applied(t, cmd, &current)

	second := Applied(t, cmd, &first)

	assert.Equal(t, first, second)
}

func TestPutIcon_ADetachedFolderStaysDetached(t *testing.T) {
	current := OwnedFixture(t)
	detached := Applied(t, commanddetach.Folder{Space: TestSpace, ID: "repo"}, &current)
	cmd := icon.Put{Space: TestSpace, Owner: ExtensionOwner(t, "git"), ID: "repo", Image: []byte("png")}

	got := Applied(t, cmd, &detached)

	stored, _ := TreeOf(t, got).Folder("repo")
	assert.True(t, stored.Detached)
	assert.Equal(t, icon.Ref([]byte("png")), stored.Style.Icon)
}

func TestPutIcon_Refusals(t *testing.T) {
	current := OwnedFixture(t)
	foreign := icon.Put{Space: TestSpace, Owner: ExtensionOwner(t, "flow"), ID: "repo", Image: []byte("png")}
	empty := icon.Put{Space: TestSpace, Owner: ExtensionOwner(t, "git"), ID: "repo"}

	RefusedWith(t, foreign, &current, problem.Forbidden)
	RefusedWith(t, empty, &current, problem.InvalidArgument)
}

func TestPutIcon_IdentifiesItsAggregateAndEvent(t *testing.T) {
	cmd := icon.Put{Space: TestSpace}

	assert.Equal(t, TestSpace, cmd.AggregateID())
	assert.Equal(t, "folder.icon-put."+TestSpace, cmd.EventName())
	assert.True(t, cmd.ShouldSnapshot())
}
