package worktreepath

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestSeedPathSlug(t *testing.T) {
	cases := []struct {
		name      string
		remoteURL string
		repoPath  string
		want      string
	}{
		{
			name:      "a parseable remote seeds the full host/owner/repo identity",
			remoteURL: "git@github.com:char2cs/crowbar.git",
			repoPath:  "/Users/me/Projects/crowbar",
			want:      "github.com/char2cs/crowbar",
		},
		{
			name:      "no remote seeds the repo directory's own base name",
			remoteURL: "",
			repoPath:  "/Users/me/Projects/widget",
			want:      "widget",
		},
		{
			name:      "an unparseable remote seeds the repo directory's own base name",
			remoteURL: "not-a-url",
			repoPath:  "/Users/me/Projects/widget",
			want:      "widget",
		},
		{
			name:      "a trailing separator still yields the leaf directory",
			remoteURL: "",
			repoPath:  "/Users/me/Projects/widget/",
			want:      "widget",
		},
		{
			name:      "a traversal component is resolved before the leaf is taken",
			remoteURL: "",
			repoPath:  "/Users/me/Projects/widget/..",
			want:      "Projects",
		},
		{
			name:      "a path with no usable leaf seeds nothing",
			remoteURL: "",
			repoPath:  "..",
			want:      "",
		},
		{
			name:      "a dot path seeds nothing",
			remoteURL: "",
			repoPath:  ".",
			want:      "",
		},
		{
			name:      "the filesystem root seeds nothing",
			remoteURL: "",
			repoPath:  "/",
			want:      "",
		},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			assert.Equal(t, c.want, SeedPathSlug(c.remoteURL, c.repoPath))
		})
	}
}
