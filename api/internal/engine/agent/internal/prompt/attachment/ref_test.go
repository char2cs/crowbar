package attachment_test

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/prompt/attachment"
)

func TestMaterializeOnlyFollowsWellFormedReferences(t *testing.T) {
	dir := t.TempDir()
	require.NoError(t, os.WriteFile(filepath.Join(dir, "a.png"), []byte("x"), 0o600))
	tests := []struct {
		name string
		text string
	}{
		{"a reference with a nested path", "[a](chats/" + threadID + "/attachments/sub/a.png)"},
		{"a reference with a space", "[a](chats/" + threadID + "/attachments/a b.png)"},
		{"a bare path without a link", "chats/" + threadID + "/attachments/a.png"},
		{"a link outside the chat attachments", "[a](chats/" + threadID + "/files/a.png)"},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			assert.Equal(t, tc.text, attachment.Materialize(dir, threadID, tc.text))
		})
	}
}
