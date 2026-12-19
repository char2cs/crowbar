package migration

import (
	"slices"
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/char2cs/crowbar/api/internal/domain/folder/style"
	"github.com/char2cs/crowbar/api/internal/testutil"
)

func TestFoldersImpl_FillsTheStyleFromTheLegacyLabelAndEmoji(t *testing.T) {
	h := testutil.FixtureHome(t)
	written := writeFolders(t, h, newFoldersCorpus(t, h))

	tests := []struct {
		name  string
		id    string
		style style.Style
	}{
		{"a repo keeps its emoji and name in mono", "r1", style.Style{Icon: "🧪", TitleFrom: style.TitleFromLabel, Font: style.FontMono, Label: "app"}},
		{"a repo without an emoji has no icon yet", "r3", style.Style{TitleFrom: style.TitleFromLabel, Font: style.FontMono, Label: "lib"}},
		{"an unlocked worktree draws its thread with the branch as label", "w1", style.Style{TitleFrom: style.TitleFromThread, Label: "feat"}},
		{"a locked worktree draws its branch in mono", "w3", style.Style{TitleFrom: style.TitleFromLabel, Font: style.FontMono, Label: "release"}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			assert.Equal(t, tt.style, written.folders[tt.id].Style)
		})
	}
}

func TestFoldersImpl_StoresAnUploadedRepoImageThroughTheFolderIconWriter(t *testing.T) {
	h := testutil.FixtureHome(t)
	corpus := newFoldersCorpus(t, h)
	written := writeFolders(t, h, corpus)

	assert.Equal(t, map[string][]byte{"r3": corpus.icon}, written.icons)
	assert.Less(t, slices.Index(written.puts, "folder:r3"), slices.Index(written.puts, "icon:r3"))
}
