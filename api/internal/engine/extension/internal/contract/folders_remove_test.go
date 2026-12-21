package contract_test

import (
	"testing"

	wittypes "github.com/char2cs/crowbar/api/internal/engine/extension/runtime/wit/types"

	"github.com/char2cs/crowbar/api/internal/domain/origin"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/domain/folder"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/model"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/model/fault"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/model/threadview"
)

func refused(
	reason string,
) wittypes.Error {
	return wittypes.ErrorDenied{Value: wittypes.DenialRefused{Value: reason}}
}

func workAExists() func(*world) {
	return withResolves(map[string]string{"/work/a": "/work/a"})
}

func TestFoldersRemoveRule(t *testing.T) {
	guarded := refused("only the user or the prepare action that made this folder removes it now")
	leased := refused("folder is under another call's lease")
	ready := storedFolder(repoKey, "/work/a", folder.Ready(), "")
	failed := storedFolder(repoKey, "", folder.Failed("boom"), "")
	busyElsewhere := storedFolder(repoKey, "", folder.Busy("other-op"), "")
	tests := []struct {
		name    string
		arrange []func(*world)
		origin  func(*testing.T) origin.Origin
		want    wittypes.Error
		removed int
	}{
		{
			name:    "a ready folder whose path is gone, from an event",
			arrange: []func(*world){withFolders(storedFolder(repoKey, "/work/gone", folder.Ready(), ""))},
			origin:  eventOrigin,
			removed: 1,
		},
		{name: "a ready folder with a path that exists, from the user", arrange: []func(*world){withFolders(ready), workAExists()}, origin: userOrigin, removed: 1},
		{name: "a ready folder with a path that exists, from an agent", arrange: []func(*world){withFolders(ready), workAExists()}, origin: agentOrigin, want: guarded},
		{
			name:    "that folder inside the prepare that upserted it",
			arrange: []func(*world){withFolders(ready), workAExists(), withPrepare(repoKey)},
			origin:  eventOrigin,
			removed: 1,
		},
		{name: "a failed folder from an event", arrange: []func(*world){withFolders(failed)}, origin: eventOrigin, want: guarded},
		{name: "a failed folder from the user", arrange: []func(*world){withFolders(failed)}, origin: userOrigin, removed: 1},
		{
			name:    "a busy folder under another call's lease, whatever the origin",
			arrange: []func(*world){withFolders(busyElsewhere), withOpenOperation()},
			origin:  userOrigin,
			want:    leased,
		},
		{name: "a busy folder with no operation open in this call", arrange: []func(*world){withFolders(busyElsewhere)}, origin: userOrigin, want: leased},
		{
			name:    "a busy folder under this call's own lease, from the user",
			arrange: []func(*world){withFolders(storedFolder(repoKey, "", folder.Busy(openedOp), "")), withOpenOperation()},
			origin:  userOrigin,
			removed: 1,
		},
		{
			name:    "a folder whose path exists and that holds threads",
			arrange: []func(*world){withFolders(ready), workAExists(), withThreads(threadview.ThreadInfo{ID: threadOne})},
			origin:  userOrigin,
			want:    wittypes.ErrorInvalid{Value: "invalid: folder still holds threads: delete them first"},
		},
		{
			name:    "a folder whose path is gone that holds threads",
			arrange: []func(*world){withFolders(storedFolder(repoKey, "/work/gone", folder.Ready(), "")), withThreads(threadview.ThreadInfo{ID: threadOne})},
			origin:  userOrigin,
			removed: 1,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			w := newWorld().arrange(tt.arrange...)

			result, err := w.api().Remove(w.ctx(t, tt.origin(t), nil), spaceID, repoKey)

			require.NoError(t, err)
			require.Equal(t, tt.want != nil, result.Failed)
			require.Equal(t, tt.want, result.Err)
			require.Len(t, w.removes, tt.removed)
		})
	}
}

func TestFoldersRemoveOfAMissingFolderIsForwarded(t *testing.T) {
	w := newWorld()

	result, err := w.api().Remove(w.userCtx(t), spaceID, repoKey)

	require.NoError(t, err)
	require.False(t, result.Failed)
	require.Equal(t, []model.FolderKey{repoKey}, w.removes)
}

func TestFoldersRemoveReportsAStoreFailure(t *testing.T) {
	w := newWorld()
	w.removeErr = fault.Failed{Reason: "disk"}

	result, err := w.api().Remove(w.userCtx(t), spaceID, repoKey)

	require.NoError(t, err)
	require.Equal(t, wittypes.ErrorFailed{Value: "contract: folders remove repo:/work/a: failed: disk"}, wiredError(t, result.Err))
}
