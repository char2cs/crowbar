package agent_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/engine/agent"
)

func TestAttachmentText_MaterializeSwapsLogicalRefsForStoredFiles(t *testing.T) {
	w := newWorld(t)
	text := agent.NewAttachmentText(fakePaths{})
	stored, err := agent.StagesOf(w.agent).Attachments.Upload("t1", "u1", "note.txt", []byte("hello"))
	require.NoError(t, err)
	dir := fakePaths{}.AttachmentsDir(w.home, "t1")
	tests := []struct {
		name string
		in   string
		want string
	}{
		{"a stored attachment", "read [f](chats/t1/attachments/" + stored.FileName + ")", "read [f](" + dir + "/" + stored.FileName + ")"},
		{"a missing attachment", "read [f](chats/t1/attachments/missing.txt)", "read [f](chats/t1/attachments/missing.txt)"},
		{"no attachment", "plain", "plain"},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			assert.Equal(t, tc.want, text.Materialize(w.home, "t1", tc.in))
		})
	}
}
