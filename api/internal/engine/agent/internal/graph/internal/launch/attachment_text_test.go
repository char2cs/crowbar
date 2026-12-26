package launch_test

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/graph/internal/launch"
	"github.com/char2cs/crowbar/api/internal/engine/agent/port/env"
)

type attachmentPaths struct {
	env.Paths
}

func (attachmentPaths) AttachmentsDir(
	home string,
	threadID string,
) string {
	return filepath.Join(home, "chats", threadID, "attachments")
}

func TestAttachmentText_MaterializeSwapsLogicalRefsForStoredFiles(t *testing.T) {
	home := t.TempDir()
	materialize := launch.NewAttachmentText(attachmentPaths{})
	dir := attachmentPaths{}.AttachmentsDir(home, "t1")
	require.NoError(t, os.MkdirAll(dir, 0o700))
	require.NoError(t, os.WriteFile(filepath.Join(dir, "note.txt"), []byte("hello"), 0o600))
	tests := []struct {
		name string
		in   string
		want string
	}{
		{"a stored attachment", "read [f](chats/t1/attachments/note.txt)", "read [f](" + dir + "/note.txt)"},
		{"a missing attachment", "read [f](chats/t1/attachments/missing.txt)", "read [f](chats/t1/attachments/missing.txt)"},
		{"no attachment", "plain", "plain"},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			assert.Equal(t, tc.want, materialize(home, "t1", tc.in))
		})
	}
}
