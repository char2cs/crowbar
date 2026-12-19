package wire_test

import (
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/domain"
	"github.com/char2cs/crowbar/api/internal/domain/folder"

	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/model"
	"github.com/char2cs/crowbar/api/internal/engine/extension/runtime"
)

func TestFoldersWireCarriesEveryOptionalField(t *testing.T) {
	tests := []struct {
		name string
		spec runtime.FolderSpec
		want model.FolderSpec
	}{
		{
			name: "all set",
			spec: runtime.FolderSpec{
				SpaceId: SpaceID, Key: WorktreeKey, Parent: Ptr(RepoKey), Path: Ptr("/work/a/wt"),
				Style: runtime.Style{Icon: "star", Font: runtime.FontMono, Label: "wt", Subtext: Ptr("sub"), TitleFrom: runtime.TitleFromThread, View: Ptr("v")},
				State: runtime.FolderStateFailed{Value: "boom"}, ForThread: Ptr(string(ThreadOne)),
			},
			want: model.FolderSpec{
				SpaceID: SpaceID, Key: WorktreeKey, Parent: RepoKey, Path: "/work/a/wt",
				Style:     folder.Style{Icon: "star", Font: folder.FontMono, Label: "wt", Subtext: "sub", TitleFrom: folder.TitleFromThread, View: "v"},
				State:     folder.Failed("boom"),
				ForThread: ThreadOne,
			},
		},
		{
			name: "none set",
			spec: runtime.FolderSpec{SpaceId: SpaceID, Key: RepoKey, State: runtime.FolderStateReady{}},
			want: model.FolderSpec{
				SpaceID: SpaceID, Key: RepoKey,
				Style: folder.Style{Font: folder.FontHeading, TitleFrom: folder.TitleFromThread},
				State: folder.Ready(),
			},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			w := NewWorld()
			w.CreatedThreads[domain.ThreadID(text(tt.spec.ForThread))] = true
			w.Resolves["/work/a/wt"] = "/work/a/wt"

			result, err := w.Api().Upsert(w.UserCtx(t), tt.spec, nil)

			require.NoError(t, err)
			require.False(t, result.Failed)
			require.Equal(t, tt.want, w.Upserts[0])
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
