package directory_test

import (
	"testing"

	"github.com/char2cs/crowbar/api/internal/engine/extension/registry/internal/record"

	"github.com/stretchr/testify/assert"

	"github.com/char2cs/crowbar/api/internal/domain/extension"
	"github.com/char2cs/crowbar/api/internal/engine/extension/registry/internal/contribution"
	"github.com/char2cs/crowbar/api/internal/engine/extension/registry/internal/directory"
)

func owning(
	id extension.ID,
	remove string,
) contribution.Offer {
	given := offering(id)
	given.Entry.Name = string(id) + " name"
	given.Entry.Contributions.Folders.Owner = true
	given.Entry.Contributions.Folders.Remove = remove
	return given
}

type testFolderOwnersCase struct {
	name  string
	setup func(held directory.Declarations)
	want  []directory.FolderOwner
}

func TestFolderOwners(t *testing.T) {
	tests := []testFolderOwnersCase{
		{"owners with bundled first", func(held directory.Declarations) {
			held.Registering.Hold(owning("zeta", ""), record.Position{})
			held.Activating.Serve(owning("alpha", "alpha.remove"), record.Position{})
			held.Activating.Serve(owning("git", "git.remove"), record.Position{Bundled: true})
			held.Activating.Serve(offering("plain"), record.Position{})
		}, []directory.FolderOwner{
			{ID: "git", Name: "git name", Enabled: true, Remove: "git.remove"},
			{ID: "alpha", Name: "alpha name", Enabled: true, Remove: "alpha.remove"},
			{ID: "zeta", Name: "zeta name"},
		}},
		{"no owners", func(held directory.Declarations) {
			held.Activating.Serve(offering("plain"), record.Position{})
		}, nil},
	}
	for _, tt := range tests {
		t.Run(tt.name, tt.run)
	}
}

func (tt testFolderOwnersCase) run(
	t *testing.T,
) {
	held := directory.New()
	tt.setup(held)

	owners := held.Routing.FolderOwners()

	if tt.want == nil {
		assert.Empty(t, owners)
		return
	}
	assert.Equal(t, tt.want, owners)
}
