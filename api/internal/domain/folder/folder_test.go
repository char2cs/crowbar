package folder_test

import (
	"testing"

	"github.com/char2cs/crowbar/api/internal/domain/thread"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/domain/folder"
	"github.com/char2cs/crowbar/api/internal/domain/problem"
)

func TestNew(t *testing.T) {
	tests := []struct {
		name  string
		id    string
		space string
		owner folder.Owner
		key   string
	}{
		{"user folder needs no key", "f1", "s1", folder.UserOwner(), ""},
		{"owned folder with a key", "f2", "s1", folder.ExtensionOwner("git"), "repo:/src/a"},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got, err := folder.New(tc.id, tc.space, tc.owner, tc.key)
			require.NoError(t, err)
			assert.Equal(t, tc.owner, got.Owner())
			assert.Equal(t, tc.key, got.OwnerKey)
			assert.Equal(t, folder.Ready(), got.State)
			assert.Empty(t, got.ForThread())
		})
	}
}

func TestNew_Invalid(t *testing.T) {
	tests := []struct {
		name  string
		id    string
		space string
		owner folder.Owner
		key   string
	}{
		{"no id", "", "s1", folder.UserOwner(), ""},
		{"no space", "f1", "", folder.UserOwner(), ""},
		{"owned folder without a key", "f1", "s1", folder.ExtensionOwner("git"), ""},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			_, err := folder.New(tc.id, tc.space, tc.owner, tc.key)
			require.Error(t, err)
			assert.Equal(t, problem.InvalidArgument, problem.CodeOf(err))
		})
	}
}

func TestRestore(t *testing.T) {
	fields := folder.Folder{ID: "f1", Space: "s1", Parent: "p", Order: 3, Rev: 7, Path: "/a"}

	got := folder.Restore(fields, folder.ExtensionOwner("git"), thread.ID("t1"))

	assert.Equal(t, folder.ExtensionOwner("git"), got.Owner())
	assert.Equal(t, thread.ID("t1"), got.ForThread())
	assert.Equal(t, "/a", got.Path)
	assert.Equal(t, uint64(7), got.Rev)
	assert.Equal(t, 3, got.Order)
}
