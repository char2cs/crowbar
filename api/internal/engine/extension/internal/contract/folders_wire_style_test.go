package contract_test

import (
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/domain/folder"
	"github.com/char2cs/crowbar/api/internal/engine/extension/runtime/wit"
)

func TestFoldersWireStyleEnums(t *testing.T) {
	tests := []struct {
		name      string
		font      wit.Font
		titleFrom wit.TitleFrom
		stored    folder.Style
	}{
		{name: "heading and thread", font: wit.FontHeading, titleFrom: wit.TitleFromThread, stored: folder.Style{Font: folder.FontHeading, TitleFrom: folder.TitleFromThread}},
		{name: "mono and label", font: wit.FontMono, titleFrom: wit.TitleFromLabel, stored: folder.Style{Font: folder.FontMono, TitleFrom: folder.TitleFromLabel}},
		{name: "text", font: wit.FontText, stored: folder.Style{Font: folder.FontText, TitleFrom: folder.TitleFromThread}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			w := newWorld()
			spec := readySpec(repoKey, "/work/a")
			spec.Style = wit.Style{Font: tt.font, TitleFrom: tt.titleFrom}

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
		font      wit.Font
		titleFrom wit.TitleFrom
		want      wit.Error
	}{
		{name: "unknown font", font: wit.Font(9), want: wit.ErrorInvalid{Value: "invalid: unknown font 9"}},
		{name: "unknown title source", titleFrom: wit.TitleFrom(9), want: wit.ErrorInvalid{Value: "invalid: unknown title-from 9"}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			w := newWorld()
			spec := readySpec(repoKey, "/work/a")
			spec.Style = wit.Style{Font: tt.font, TitleFrom: tt.titleFrom}

			result, err := w.api().Upsert(w.userCtx(t), spec, nil)

			require.NoError(t, err)
			require.Equal(t, tt.want, wiredError(t, result.Err))
		})
	}
}
