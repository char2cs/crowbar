package ownership_test

import (
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/domain/folder"
	"github.com/char2cs/crowbar/api/internal/domain/thread"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/contract/ownership"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/model"
)

func TestFolderLookups(t *testing.T) {
	stored := []folder.Folder{
		{ID: "f1", OwnerKey: "repo:/a", Path: "/work/a"},
		{ID: "f2", OwnerKey: "wt:/a"},
	}
	tests := []struct {
		name     string
		key      model.FolderKey
		wantID   string
		wantPath string
	}{
		{name: "found with a path", key: "repo:/a", wantID: "f1", wantPath: "/work/a"},
		{name: "found without a path", key: "wt:/a", wantID: "f2"},
		{name: "missing", key: "gone"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			found := ownership.FindFolder(stored, tt.key)

			require.Equal(t, tt.wantID != "", found != nil)
			require.Equal(t, tt.wantPath, ownership.HeldPath(found))
			require.Equal(t, thread.ID(""), ownership.HeldThread(found))
			require.Equal(t, model.FolderKey(""), ownership.FolderKeys(stored)["gone"])
			if found != nil {
				require.Equal(t, tt.key, ownership.FolderKeys(stored)[tt.wantID])
			}
		})
	}
}
