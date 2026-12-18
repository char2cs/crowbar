package record_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/app/repository/folder/internal/store/internal/spy"
	"github.com/char2cs/crowbar/api/internal/app/repository/folder/internal/store/record"
	"github.com/char2cs/crowbar/api/internal/domain"
	"github.com/char2cs/crowbar/api/internal/domain/folder"
)

func TestFolderRecord_RoundTripsEveryField(t *testing.T) {
	for _, tc := range []struct {
		name  string
		owner folder.Owner
		state folder.State
	}{
		{"user ready", folder.UserOwner(), folder.Ready()},
		{"owned busy", folder.ExtensionOwner(domain.ExtensionID("git")), folder.Busy("op-9")},
		{"owned failed", folder.ExtensionOwner(domain.ExtensionID("git")), folder.Failed("timed out")},
	} {
		t.Run(tc.name, func(t *testing.T) {
			fields := folder.Folder{
				ID: "f", Space: spy.TestSpace, Parent: "p", Order: 3, OwnerKey: "k", Path: "/x",
				Style: folder.Style{
					Icon: "image:abc", TitleFrom: folder.TitleFromLabel, Font: folder.FontMono,
					Label: "L", Subtext: "S", View: "v",
				},
				State: tc.state, Detached: true, Rev: 7,
			}
			original := folder.Restore(fields, tc.owner, domain.ThreadID("t1"))

			restored, err := record.FolderRecordOf(original).Folder()

			require.NoError(t, err)
			assert.Equal(t, original, restored)
		})
	}
}
