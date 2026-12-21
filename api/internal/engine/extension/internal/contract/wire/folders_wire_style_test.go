package wire_test

import (
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/domain/folder"
	"github.com/char2cs/crowbar/api/internal/domain/folder/style"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/contract/wire"
	wittypes "github.com/char2cs/crowbar/api/internal/engine/extension/runtime/wit/types"
)

func TestFoldersWireStyleEnums(t *testing.T) {
	tests := []struct {
		name      string
		font      wittypes.Font
		titleFrom wittypes.TitleFrom
		stored    style.Style
	}{
		{name: "heading and thread", font: wittypes.FontHeading, titleFrom: wittypes.TitleFromThread, stored: style.Style{Font: style.FontHeading, TitleFrom: style.TitleFromThread}},
		{name: "mono and label", font: wittypes.FontMono, titleFrom: wittypes.TitleFromLabel, stored: style.Style{Font: style.FontMono, TitleFrom: style.TitleFromLabel}},
		{name: "text", font: wittypes.FontText, stored: style.Style{Font: style.FontText, TitleFrom: style.TitleFromThread}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			spec := readySpec(repoKey, "/work/a")
			spec.Style = wittypes.Style{Font: tt.font, TitleFrom: tt.titleFrom}

			modeled, err := wire.ModelSpec(spec, "")

			require.NoError(t, err)
			require.Equal(t, tt.stored, modeled.Style)
			back := wire.WireFolder(folder.Folder{Style: modeled.Style}, nil).Spec.Style
			require.Equal(t, tt.font, back.Font)
			require.Equal(t, tt.titleFrom, back.TitleFrom)
		})
	}
}

func TestFoldersWireStyleRefusesUnknownEnums(t *testing.T) {
	tests := []struct {
		name      string
		font      wittypes.Font
		titleFrom wittypes.TitleFrom
		want      string
	}{
		{name: "unknown font", font: wittypes.Font(9), want: "invalid: unknown font 9"},
		{name: "unknown title source", titleFrom: wittypes.TitleFrom(9), want: "invalid: unknown title-from 9"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			spec := readySpec(repoKey, "/work/a")
			spec.Style = wittypes.Style{Font: tt.font, TitleFrom: tt.titleFrom}

			_, err := wire.ModelSpec(spec, "")

			require.EqualError(t, err, tt.want)
		})
	}
}
