package agent_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/engine/agent"
)

func TestAttachmentRefs_RestoreDurableRefsRewritesPathsUnderTheThreadsAttachmentsDirectory(t *testing.T) {
	w := newWorld(t)
	refs := agent.NewAttachmentRefs(fakePaths{}, w.home)
	dir := fakePaths{}.AttachmentsDir(w.home, "t1")
	other := fakePaths{}.AttachmentsDir(w.home, "t2")
	tests := []struct {
		name string
		text string
		want string
	}{
		{"one reference", "see (" + dir + "/note.txt)", "see (chats/t1/attachments/note.txt)"},
		{"every reference", dir + "/a.png " + dir + "/b.png", "chats/t1/attachments/a.png chats/t1/attachments/b.png"},
		{"another thread's path", other + "/a.png", other + "/a.png"},
		{"no reference", "plain text", "plain text"},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got, err := refs.RestoreDurableRefs(t.Context(), "t1", tc.text)

			require.NoError(t, err)
			assert.Equal(t, tc.want, got)
		})
	}
}
