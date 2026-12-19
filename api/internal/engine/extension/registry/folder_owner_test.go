package registry_test

import (
	"context"
	"testing"

	"github.com/char2cs/crowbar/api/internal/domain/extension"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/engine/extension/registry"
)

func owning(
	id extension.ID,
	remove string,
) registry.Offer {
	given := named(offer(id), string(id)+" name")
	given.Entry.Contributions.Folders.Owner = true
	given.Entry.Contributions.Folders.Remove = remove
	if remove != "" {
		given.Entry.Contributions.Handlers = []string{remove}
	}
	return given
}

func TestFolderOwners(t *testing.T) {
	ctx := context.Background()
	e := newEnrolment(t)
	require.NoError(t, e.enroll("1.0.0"))
	for _, given := range []registry.Offer{owning("zeta", ""), owning("alpha", "alpha.remove"), offer("plain")} {
		installed(ctx, t, e.registry, given)
	}
	require.NoError(t, e.registry.Enable(ctx, "alpha"))

	owners := e.registry.FolderOwners()

	assert.Equal(t, []registry.FolderOwner{
		{ID: gitID, Name: "Git", Enabled: true, Remove: "git.remove"},
		{ID: "alpha", Name: "alpha name", Enabled: true, Remove: "alpha.remove"},
		{ID: "zeta", Name: "zeta name"},
	}, owners)
}
