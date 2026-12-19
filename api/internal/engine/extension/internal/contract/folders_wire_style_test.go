package contract_test

import (
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/domain/folder"
	wittypes "github.com/char2cs/crowbar/api/internal/engine/extension/runtime/wit/types"
)

func TestFoldersWireStyleEnums(t *testing.T) {
	tests := []struct {
		name      string
		font      wittypes.Font
		titleFrom wittypes.TitleFrom
		stored    folder.Style
	}{
		{name: "heading and thread", font: wittypes.FontHeading, titleFrom: wittypes.TitleFromThread, stored: folder.Style{Font: folder.FontHeading, TitleFrom: folder.TitleFromThread}},
		{name: "mono and label", font: wittypes.FontMono, titleFrom: wittypes.TitleFromLabel, stored: folder.Style{Font: folder.FontMono, TitleFrom: folder.TitleFromLabel}},
		{name: "text", font: wittypes.FontText, stored: folder.Style{Font: folder.FontText, TitleFrom: folder.TitleFromThread}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			w := newWorld()
			spec := readySpec(repoKey, "/work/a")
			spec.Style = wittypes.Style{Font: tt.font, TitleFrom: tt.titleFrom}

			result, err := w.api().Upsert(w.userCtx(t), spec, nil)

			require.NoError(t, err)
			require.False(t, result.Failed)
			require.Equal(t, tt.stored, w.upserts[0].Style)
			require.Equal(t, tt.font, result.Ok.Spec.Style.Font)
			require.Equal(t, tt.titleFrom, result.Ok.Spec.Style.TitleFrom)
		})
	}
}

func TestFoldersWireStyleRefusesUnknownEnums(t *testing.T) {
	tests := []struct {
		name      string
		font      wittypes.Font
		titleFrom wittypes.TitleFrom
		want      wittypes.Error
	}{
		{name: "unknown font", font: wittypes.Font(9), want: wittypes.ErrorInvalid{Value: "invalid: unknown font 9"}},
		{name: "unknown title source", titleFrom: wittypes.TitleFrom(9), want: wittypes.ErrorInvalid{Value: "invalid: unknown title-from 9"}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			w := newWorld()
			spec := readySpec(repoKey, "/work/a")
			spec.Style = wittypes.Style{Font: tt.font, TitleFrom: tt.titleFrom}

			result, err := w.api().Upsert(w.userCtx(t), spec, nil)

			require.NoError(t, err)
			require.Equal(t, tt.want, wiredError(t, result.Err))
		})
	}
}
