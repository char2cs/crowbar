package folder_test

import (
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/domain/folder"
	"github.com/char2cs/crowbar/api/internal/domain/problem"
)

func TestStyle_AcceptedOnWrite(t *testing.T) {
	tests := []struct {
		name  string
		style folder.Style
	}{
		{"empty", folder.Style{}},
		{"thread title in the heading font", folder.Style{TitleFrom: folder.TitleFromThread, Font: folder.FontHeading}},
		{"label title in the mono font", folder.Style{TitleFrom: folder.TitleFromLabel, Font: folder.FontMono}},
		{"an image icon", folder.Style{Icon: "image:0123abcd", Font: folder.FontText}},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			tree := fixture(t)
			update := updateOf(t, tree, "wt-b")
			update.Style = tc.style

			_, err := tree.Update("wt-b", update)

			require.NoError(t, err)
		})
	}
}

func TestStyle_RefusedOnWrite(t *testing.T) {
	tests := []struct {
		name  string
		style folder.Style
	}{
		{"unknown title source", folder.Style{TitleFrom: "name"}},
		{"unknown font", folder.Style{Font: "serif"}},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			tree := fixture(t)
			update := updateOf(t, tree, "wt-b")
			update.Style = tc.style

			_, err := tree.Update("wt-b", update)

			require.Error(t, err)
			requireCode(t, problem.InvalidArgument, err)
		})
	}
}
