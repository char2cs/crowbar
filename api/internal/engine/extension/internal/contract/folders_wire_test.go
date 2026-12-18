package contract_test

import (
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/domain"
	"github.com/char2cs/crowbar/api/internal/domain/folder"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/model"
	"github.com/char2cs/crowbar/api/internal/engine/extension/runtime/wit"
)

func TestFoldersWireCarriesEveryOptionalField(t *testing.T) {
	tests := []struct {
		name string
		spec wit.FolderSpec
		want model.FolderSpec
	}{
		{
			name: "all set",
			spec: wit.FolderSpec{
				SpaceId: spaceID, Key: worktreeKey, Parent: ptr(repoKey), Path: ptr("/work/a/wt"),
				Style: wit.Style{Icon: "star", Font: wit.FontMono, Label: "wt", Subtext: ptr("sub"), TitleFrom: wit.TitleFromThread, View: ptr("v")},
				State: wit.FolderStateFailed{Value: "boom"}, ForThread: ptr(string(threadOne)),
			},
			want: model.FolderSpec{
				SpaceID: spaceID, Key: worktreeKey, Parent: repoKey, Path: "/work/a/wt",
				Style:     folder.Style{Icon: "star", Font: folder.FontMono, Label: "wt", Subtext: "sub", TitleFrom: folder.TitleFromThread, View: "v"},
				State:     folder.Failed("boom"),
				ForThread: threadOne,
			},
		},
		{
			name: "none set",
			spec: wit.FolderSpec{SpaceId: spaceID, Key: repoKey, State: wit.FolderStateReady{}},
			want: model.FolderSpec{
				SpaceID: spaceID, Key: repoKey,
				Style: folder.Style{Font: folder.FontHeading, TitleFrom: folder.TitleFromThread},
				State: folder.Ready(),
			},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			w := newWorld()
			w.createdThreads[domain.ThreadID(text(tt.spec.ForThread))] = true
			w.resolves["/work/a/wt"] = "/work/a/wt"

			result, err := w.api().Upsert(w.userCtx(t), tt.spec, nil)

			require.NoError(t, err)
			require.False(t, result.Failed)
			require.Equal(t, tt.want, w.upserts[0])
		})
	}
}

func text(
	value *string,
) string {
	if value == nil {
		return ""
	}
	return *value
}
