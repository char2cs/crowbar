package wire_test

import (
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/domain/folder"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/contract/host/folderhost/foldertest"
	"github.com/char2cs/crowbar/api/internal/engine/extension/runtime"
)

func TestFoldersWireStyleEnums(t *testing.T) {
	tests := []struct {
		name      string
		font      runtime.Font
		titleFrom runtime.TitleFrom
		stored    folder.Style
	}{
		{name: "heading and thread", font: runtime.FontHeading, titleFrom: runtime.TitleFromThread, stored: folder.Style{Font: folder.FontHeading, TitleFrom: folder.TitleFromThread}},
		{name: "mono and label", font: runtime.FontMono, titleFrom: runtime.TitleFromLabel, stored: folder.Style{Font: folder.FontMono, TitleFrom: folder.TitleFromLabel}},
		{name: "text", font: runtime.FontText, stored: folder.Style{Font: folder.FontText, TitleFrom: folder.TitleFromThread}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			w := foldertest.NewWorld()
			spec := foldertest.ReadySpec(foldertest.RepoKey, "/work/a")
			spec.Style = runtime.Style{Font: tt.font, TitleFrom: tt.titleFrom}

			result, err := w.Api().Upsert(w.UserCtx(t), spec, nil)

			require.NoError(t, err)
			require.False(t, result.Failed)
			require.Equal(t, tt.stored, w.Upserts[0].Style)
			require.Equal(t, tt.font, result.Ok.Spec.Style.Font)
			require.Equal(t, tt.titleFrom, result.Ok.Spec.Style.TitleFrom)
		})
	}
}

func TestFoldersWireStyleRefusesUnknownEnums(t *testing.T) {
	tests := []struct {
		name      string
		font      runtime.Font
		titleFrom runtime.TitleFrom
		want      runtime.Error
	}{
		{name: "unknown font", font: runtime.Font(9), want: runtime.ErrorInvalid{Value: "invalid: unknown font 9"}},
		{name: "unknown title source", titleFrom: runtime.TitleFrom(9), want: runtime.ErrorInvalid{Value: "invalid: unknown title-from 9"}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			w := foldertest.NewWorld()
			spec := foldertest.ReadySpec(foldertest.RepoKey, "/work/a")
			spec.Style = runtime.Style{Font: tt.font, TitleFrom: tt.titleFrom}

			result, err := w.Api().Upsert(w.UserCtx(t), spec, nil)

			require.NoError(t, err)
			require.Equal(t, tt.want, foldertest.WiredError(t, result.Err))
		})
	}
}
