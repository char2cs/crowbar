package folderplan_test

import (
	"slices"
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/char2cs/crowbar/api/internal/adapter/migration/internal/fixture/folderfix"
	"github.com/char2cs/crowbar/api/internal/domain/folder"
	"github.com/char2cs/crowbar/api/internal/testutil"
)

func TestFoldersImpl_FillsTheStyleFromTheLegacyLabelAndEmoji(t *testing.T) {
	h := testutil.FixtureHome(t)
	written := folderfix.WriteFolders(t, h, folderfix.NewFoldersCorpus(t, h))

	tests := []struct {
		name  string
		id    string
		style folder.Style
	}{
		{"a repo keeps its emoji and name in mono", "r1", folder.Style{Icon: "🧪", TitleFrom: folder.TitleFromLabel, Font: folder.FontMono, Label: "app"}},
		{"a repo without an emoji has no icon yet", "r3", folder.Style{TitleFrom: folder.TitleFromLabel, Font: folder.FontMono, Label: "lib"}},
		{"an unlocked worktree draws its thread with the branch as label", "w1", folder.Style{TitleFrom: folder.TitleFromThread, Label: "feat"}},
		{"a locked worktree draws its branch in mono", "w3", folder.Style{TitleFrom: folder.TitleFromLabel, Font: folder.FontMono, Label: "release"}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			assert.Equal(t, tt.style, written.Folders[tt.id].Style)
		})
	}
}

func TestFoldersImpl_StoresAnUploadedRepoImageThroughTheFolderIconWriter(t *testing.T) {
	h := testutil.FixtureHome(t)
	corpus := folderfix.NewFoldersCorpus(t, h)
	written := folderfix.WriteFolders(t, h, corpus)

	assert.Equal(t, map[string][]byte{"r3": corpus.Icon}, written.Icons)
	assert.Less(t, slices.Index(written.Puts, "folder:r3"), slices.Index(written.Puts, "icon:r3"))
}
