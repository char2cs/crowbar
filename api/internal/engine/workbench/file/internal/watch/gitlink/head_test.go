package gitlink_test

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/engine/workbench/file/internal/watch/gitlink"
)

type headCase struct {
	name   string
	link   string
	want   string
	linked bool
}

func (tc headCase) run(t *testing.T) {
	root := t.TempDir()
	if tc.link != "" {
		require.NoError(t, os.WriteFile(filepath.Join(root, ".git"), []byte(tc.link), 0o600))
	}

	path, linked := gitlink.HeadOf(root)

	assert.Equal(t, tc.linked, linked)
	if tc.linked {
		assert.Equal(t, filepath.Join(root, tc.want), path)
	}
}

func TestHeadOfFollowsOnlyAGitDirLink(t *testing.T) {
	cases := []headCase{
		{name: "no git at all"},
		{name: "some other file", link: "notes\n"},
		{name: "relative link", link: "gitdir: store\n", want: filepath.Join("store", "HEAD"), linked: true},
	}
	for _, tc := range cases {
		t.Run(tc.name, tc.run)
	}
}
