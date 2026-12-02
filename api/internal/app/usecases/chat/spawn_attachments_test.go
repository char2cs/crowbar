package chat_test

import (
	"os"
	"path/filepath"
	"slices"
	"testing"

	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	agentusecase "github.com/char2cs/crowbar/api/internal/app/usecases/chat"
	"github.com/char2cs/crowbar/api/internal/core/paths/worktreepath"
)

func TestSubmitPrompt_MaterializesAttachmentsAndRewritesTheDispatchedMessage(t *testing.T) {
	f := newFixture(t)
	chatID, _ := f.spawn(t, "claude")

	stored, err := f.usecase.UploadAttachment(f.ctx, chatID, agentusecase.UploadAttachmentInput{
		ID: "ab12", OriginalName: "photo.png", Data: []byte("bytes"),
	})
	require.NoError(t, err)

	text := "check this out ![photo](" + stored.Ref + ")"
	_, err = f.usecase.SubmitPrompt(f.ctx, chatID, text, uuid.NewString(), "", nil)
	require.NoError(t, err)

	last := f.term.calls[len(f.term.calls)-1]
	absPath := filepath.ToSlash(filepath.Join(
		worktreepath.AttachmentsDir(f.ws.home, chatID), stored.FileName))
	wantText := "check this out ![photo](" + absPath + ")"
	assert.Equal(t, -1, slices.Index(last.argv, text), "the raw durable ref must never reach the CLI's argv")
	assert.NotEqual(t, -1, slices.Index(last.argv, wantText))
}

func TestSubmitPrompt_NoAttachmentReference_DispatchesTheTextUnchanged(t *testing.T) {
	f := newFixture(t)
	chatID, _ := f.spawn(t, "claude")

	text := "just a plain message, no attachments"
	_, err := f.usecase.SubmitPrompt(f.ctx, chatID, text, uuid.NewString(), "", nil)
	require.NoError(t, err)

	last := f.term.calls[len(f.term.calls)-1]
	assert.NotEqual(t, -1, slices.Index(last.argv, text))
}

func TestUploadAttachment_LivesWithTheChatNotItsWorkspace(t *testing.T) {
	f := newFixture(t)
	chatID, _ := f.spawn(t, "claude")
	stored, err := f.usecase.UploadAttachment(f.ctx, chatID, agentusecase.UploadAttachmentInput{
		ID: "ab12", OriginalName: "photo.png", Data: []byte("bytes"),
	})
	require.NoError(t, err)
	assert.FileExists(t, filepath.Join(f.ws.home, "chats", chatID, "attachments", stored.FileName))

	f.ws.chatsDir = filepath.Join(f.ws.home, "projects", "p1", "slug", "moved", "chats")
	data, _, err := f.usecase.ReadAttachment(f.ctx, chatID, stored.FileName)
	require.NoError(t, err, "a workspace move does not lose the chat's attachments")
	assert.Equal(t, []byte("bytes"), data)

	require.NoError(t, f.usecase.PurgeChat(f.ctx, chatID))
	assert.Empty(t, filesNamed(t, f.ws.home, stored.FileName), "a deleted chat leaves no attachment on disk")
}

func filesNamed(t *testing.T, root, name string) []string {
	t.Helper()
	var found []string
	require.NoError(t, filepath.WalkDir(root, func(path string, d os.DirEntry, err error) error {
		if err == nil && d.Name() == name {
			found = append(found, path)
		}
		return err
	}))
	return found
}
