package extension_test

import (
	"fmt"
	"reflect"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/app/flow/structure"
	"github.com/char2cs/crowbar/api/internal/domain"
	"github.com/char2cs/crowbar/api/internal/domain/folder"
	"github.com/char2cs/crowbar/api/internal/domain/operation"
	"github.com/char2cs/crowbar/api/internal/engine/extension"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/model/fault"
)

var _ structure.SpaceExtensions = (*extension.SpaceOwners)(nil)

type spaceOwnersCase struct {
	name string
	edit func(manifest string) string
	want []folder.SpaceOwner
}

func TestSpaceOwnersOwners(t *testing.T) {
	tests := []spaceOwnersCase{
		{name: "an owner that declares a remove", edit: owning, want: []folder.SpaceOwner{{ID: demoID, Name: "Demo", Enabled: true, Removes: true}}},
		{name: "an extension that owns no folder", edit: identity},
	}
	for _, tc := range tests {
		t.Run(tc.name, tc.check)
	}
}

func (c spaceOwnersCase) check(t *testing.T) {
	r := newRig(t)
	r.turnOnEdited(t, c.edit)

	assert.Equal(t, c.want, extension.NewSpaceOwners(r.ext).Owners())
}

type removeCase struct {
	name    string
	edit    func(manifest string) string
	missing bool
}

func TestSpaceOwnersRemove(t *testing.T) {
	tests := []removeCase{
		{name: "an owner that declares a remove", edit: owning},
		{name: "an extension that declares none", edit: identity, missing: true},
	}
	for _, tc := range tests {
		t.Run(tc.name, tc.check)
	}
}

func (c removeCase) check(t *testing.T) {
	r := newRig(t)
	r.turnOnEdited(t, c.edit)
	removal := folder.SpaceRemoval{
		Owner:   demoID,
		Folder:  folder.Folder{ID: "folder-1", Space: spaceOne, OwnerKey: "repo"},
		Origin:  domain.UserOrigin(),
		Key:     "key/folder-1",
		Consent: operation.DiscardWorkAtRisk,
	}

	err := extension.NewSpaceOwners(r.ext).Remove(t.Context(), removal)

	calls := r.guest.called("action")
	if c.missing {
		require.ErrorIs(t, err, fault.ErrNotFound)
		assert.Empty(t, calls)
		return
	}
	require.NoError(t, err)
	require.Len(t, calls, 1)
	assert.Equal(t, "demo.remove", calls[0].args[0])
	scope := fmt.Sprintf("%+v", calls[0].args[1])
	for _, fragment := range []string{"SpaceId:space-1", "SpaceRoot:/spaces/one", "FolderKey:", "IdempotencyKey:"} {
		assert.Contains(t, scope, fragment)
	}
}

func TestSpaceOwnersActRunsTheDeclaredActionWithTheStoredCall(t *testing.T) {
	r := newRig(t)
	r.turnOnEdited(t, owning)

	err := extension.NewSpaceOwners(r.ext).Act(t.Context(), folder.SpaceAction{
		Owner:     demoID,
		Folder:    folder.Folder{ID: "folder-1", Space: spaceOne, OwnerKey: "repo"},
		Action:    "demo.discard",
		Values:    `{"a":1}`,
		Origin:    domain.UserOrigin(),
		Key:       "key/folder-1",
		Consent:   operation.DiscardWorkAtRisk,
		Operation: "op-1",
		State:     []byte(`{"checked":true}`),
	})

	require.NoError(t, err)
	calls := r.guest.called("action")
	require.Len(t, calls, 1)
	assert.Equal(t, "demo.discard", calls[0].args[0])
	scope := reflect.ValueOf(calls[0].args[1])
	for field, want := range map[string]string{"FolderKey": "repo", "IdempotencyKey": "key/folder-1", "RetryState": `{"checked":true}`} {
		assert.Equal(t, want, reflect.Indirect(scope.FieldByName(field)).String(), field)
	}
}
