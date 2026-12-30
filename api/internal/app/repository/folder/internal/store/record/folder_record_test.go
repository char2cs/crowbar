package record_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/app/repository/folder/internal/store/record"
	"github.com/char2cs/crowbar/api/internal/domain/extension"
	"github.com/char2cs/crowbar/api/internal/domain/extension/threadflow"
	"github.com/char2cs/crowbar/api/internal/domain/folder"
	"github.com/char2cs/crowbar/api/internal/domain/folder/option"
	"github.com/char2cs/crowbar/api/internal/domain/folder/style"
	"github.com/char2cs/crowbar/api/internal/domain/thread"
)

func TestFolderRecord_RoundTripsEveryField(t *testing.T) {
	for _, tc := range []struct {
		name  string
		owner folder.Owner
		state folder.State
	}{
		{"user ready", folder.UserOwner(), folder.Ready()},
		{"owned busy", folder.ExtensionOwner(extension.ID("git")), folder.Busy("op-9")},
		{"owned failed", folder.ExtensionOwner(extension.ID("git")), folder.Failed("timed out")},
	} {
		t.Run(tc.name, func(t *testing.T) {
			fields := folder.Folder{
				ID: "f", Space: TestSpace, Parent: "p", Order: 3, OwnerKey: "k", Path: "/x",
				Style: style.Style{
					Icon: "image:abc", TitleFrom: style.TitleFromLabel, Font: style.FontMono,
					Label: "L", Subtext: "S", View: "v",
				},
				State: tc.state, Detached: true, Rev: 7, Removing: true,
				Options: option.Options{
					NewestFirst: true, Folded: true, Fixed: true, Attention: option.AttentionFailed,
					Flow: threadflow.Ref{Extension: "flow", ID: "change"},
				},
			}
			original := folder.Restore(fields, tc.owner, thread.ID("t1"))

			restored, err := record.FolderRecordOf(original).Folder()

			require.NoError(t, err)
			assert.Equal(t, original, restored)
		})
	}
}
