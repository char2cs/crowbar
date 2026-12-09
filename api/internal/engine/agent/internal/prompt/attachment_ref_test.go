package prompt_test

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/core/paths/worktreepath"
)

func stored(
	t *testing.T,
	w *world,
	name string,
) string {
	t.Helper()
	dir := worktreepath.AttachmentsDir(w.home, threadID)
	require.NoError(t, os.MkdirAll(dir, 0o755))
	path := filepath.Join(dir, name)
	require.NoError(t, os.WriteFile(path, []byte("x"), 0o600))
	return filepath.ToSlash(path)
}

func TestSendTypedReferencesTheStoredAttachmentFileButRecordsTheLogicalText(t *testing.T) {
	w := newWorld(t, "claude")
	w.idleComposer(t)
	path := stored(t, w, "a.png")
	text := "see [a](chats/" + threadID + "/attachments/a.png) now"

	_, err := w.prompt.Send(t.Context(), threadID, text, requestA)

	require.NoError(t, err)
	assert.Equal(t, []string{"\x1b[200~see [a](" + path + ") now\x1b[201~\r"}, w.term.writes)
	recorded := w.pending(t)
	assert.Equal(t, text, recorded.Text)
	assert.Equal(t, "see [a]("+path+") now", recorded.Dispatch)
}

func TestSendLeavesReferencesAloneThatAreNotThisThreadsStoredFiles(t *testing.T) {
	cases := []struct {
		name string
		text string
	}{
		{"another thread", "[a](chats/other/attachments/a.png)"},
		{"a missing file", "[a](chats/" + threadID + "/attachments/missing.png)"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			w := newWorld(t, "claude")
			w.idleComposer(t)
			stored(t, w, "a.png")

			_, err := w.prompt.Send(t.Context(), threadID, tc.text, requestA)

			require.NoError(t, err)
			assert.Equal(t, []string{"\x1b[200~" + tc.text + "\x1b[201~\r"}, w.term.writes)
			assert.Empty(t, w.pending(t).Dispatch)
		})
	}
}

func TestSendPushesTheStoredAttachmentFileOverAPI(t *testing.T) {
	w := newWorld(t, "codex")
	w.api.connected[runnerOne] = true
	path := stored(t, w, "a.png")

	_, err := w.prompt.Send(t.Context(), threadID, "[a](chats/"+threadID+"/attachments/a.png) twice [a](chats/"+threadID+"/attachments/a.png)", requestA)

	require.NoError(t, err)
	require.Len(t, w.api.pushed, 1)
	assert.Equal(t, "["+"a]("+path+") twice [a]("+path+")", w.api.pushed[0]["text"])
}
