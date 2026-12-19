package attachment_test

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/prompt/attachment"
)

const threadID = "t1"

func TestMaterialize(t *testing.T) {
	dir := t.TempDir()
	require.NoError(t, os.WriteFile(filepath.Join(dir, "a.png"), []byte("x"), 0o600))
	stored := filepath.ToSlash(filepath.Join(dir, "a.png"))
	own := "(chats/" + threadID + "/attachments/a.png)"
	cases := []struct {
		name string
		text string
		want string
	}{
		{name: "a stored file is referenced by its path", text: "see [a]" + own + " now", want: "see [a](" + stored + ") now"},
		{name: "a repeated reference is replaced everywhere", text: "[a]" + own + " twice [a]" + own, want: "[a](" + stored + ") twice [a](" + stored + ")"},
		{name: "another thread's file is left alone", text: "[a](chats/other/attachments/a.png)", want: "[a](chats/other/attachments/a.png)"},
		{name: "a missing file is left alone", text: "[a](chats/" + threadID + "/attachments/missing.png)", want: "[a](chats/" + threadID + "/attachments/missing.png)"},
		{name: "text without references is unchanged", text: "plain", want: "plain"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got := attachment.Materialize(dir, threadID, tc.text)

			assert.Equal(t, tc.want, got)
		})
	}
}
