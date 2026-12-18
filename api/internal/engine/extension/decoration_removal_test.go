package extension_test

import (
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/app/flow/reconcile"
	"github.com/char2cs/crowbar/api/internal/engine/extension"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/model/fault"
)

var _ reconcile.RemovedDecorations = (*extension.Extension)(nil)

type closeSpaceCase struct {
	name    string
	space   string
	invalid bool
}

func TestCloseSpace(t *testing.T) {
	tests := []closeSpaceCase{
		{name: "a space", space: spaceOne},
		{name: "an empty space id", invalid: true},
	}
	for _, tc := range tests {
		t.Run(tc.name, tc.check)
	}
}

func (c closeSpaceCase) check(t *testing.T) {
	err := newRig(t).ext.CloseSpace(t.Context(), c.space)

	if c.invalid {
		require.ErrorIs(t, err, fault.ErrInvalid)
		return
	}
	require.NoError(t, err)
}

type deleteTargetCase struct {
	name    string
	space   string
	kind    string
	id      string
	invalid bool
}

func TestDeleteTarget(t *testing.T) {
	tests := []deleteTargetCase{
		{name: "a folder target", space: spaceOne, kind: "folder", id: "folder-1"},
		{name: "a target without an id", space: spaceOne, kind: "folder", invalid: true},
		{name: "an unknown kind", space: spaceOne, kind: "banner", id: "folder-1", invalid: true},
		{name: "an empty space id", kind: "folder", id: "folder-1", invalid: true},
	}
	for _, tc := range tests {
		t.Run(tc.name, tc.check)
	}
}

func (c deleteTargetCase) check(t *testing.T) {
	err := newRig(t).ext.DeleteTarget(t.Context(), c.space, c.kind, c.id)

	if c.invalid {
		require.ErrorIs(t, err, fault.ErrInvalid)
		return
	}
	require.NoError(t, err)
}
