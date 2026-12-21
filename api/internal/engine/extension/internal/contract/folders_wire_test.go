package contract_test

import (
	"testing"

	"github.com/char2cs/crowbar/api/internal/domain/thread"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/domain/folder"
	"github.com/char2cs/crowbar/api/internal/domain/folder/style"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/model"
	wittypes "github.com/char2cs/crowbar/api/internal/engine/extension/runtime/wit/types"
)

func TestFoldersWireCarriesEveryOptionalField(t *testing.T) {
	tests := []struct {
		name string
		spec wittypes.FolderSpec
		want model.FolderSpec
	}{
		{
			name: "all set",
			spec: wittypes.FolderSpec{
				SpaceId: spaceID, Key: worktreeKey, Parent: ptr(repoKey), Path: ptr("/work/a/wt"),
				Style: wittypes.Style{Icon: "star", Font: wittypes.FontMono, Label: "wt", Subtext: ptr("sub"), TitleFrom: wittypes.TitleFromThread, View: ptr("v")},
				State: wittypes.FolderStateFailed{Value: "boom"}, ForThread: ptr(string(threadOne)),
			},
			want: model.FolderSpec{
				SpaceID: spaceID, Key: worktreeKey, Parent: repoKey, Path: "/work/a/wt",
				Style:     style.Style{Icon: "star", Font: style.FontMono, Label: "wt", Subtext: "sub", TitleFrom: style.TitleFromThread, View: "v"},
				State:     folder.Failed("boom"),
				ForThread: threadOne,
			},
		},
		{
			name: "none set",
			spec: wittypes.FolderSpec{SpaceId: spaceID, Key: repoKey, State: wittypes.FolderStateReady{}},
			want: model.FolderSpec{
				SpaceID: spaceID, Key: repoKey,
				Style: style.Style{Font: style.FontHeading, TitleFrom: style.TitleFromThread},
				State: folder.Ready(),
			},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			w := newWorld()
			w.createdThreads[thread.ID(text(tt.spec.ForThread))] = true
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
