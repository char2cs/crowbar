package folderwire_test

import (
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/domain/folder"
	"github.com/char2cs/crowbar/api/internal/domain/folder/style"
	"github.com/char2cs/crowbar/api/internal/domain/thread"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/contract/folderwire"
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
			name: "a path with dot dot is held in the form that is checked",
			spec: wittypes.FolderSpec{SpaceId: spaceID, Key: repoKey, Path: ptr("/work/link/../a/"), State: wittypes.FolderStateReady{}},
			want: model.FolderSpec{
				SpaceID: spaceID, Key: repoKey, Path: "/work/a",
				Style: style.Style{Font: style.FontHeading, TitleFrom: style.TitleFromThread},
				State: folder.Ready(),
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
			got, err := folderwire.ModelSpec(tt.spec, "")

			require.NoError(t, err)
			require.Equal(t, tt.want, got)
		})
	}
}

func ptr[T any](value T) *T { return &value }

const (
	spaceID     = "space-1"
	repoKey     = "repo:/work/a"
	worktreeKey = "wt:/a"
	threadOne   = thread.ID("thread-1")
)
