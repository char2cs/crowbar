package thread_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/app/model"
	"github.com/char2cs/crowbar/api/internal/app/usecase/thread"
	"github.com/char2cs/crowbar/api/internal/engine/agent"
)

func TestAttachmentsUploadReturnsTheStoredView(t *testing.T) {
	t.Parallel()

	stored := agent.StoredAttachment{Ref: "r", FileName: "a.txt", Size: 3, ContentType: "text/plain"}
	usecase := newUsecase(&fakeAgent{}, &fakeFiles{stored: stored})

	got, err := usecase.Attachments.Upload(thread.UploadRequest{Thread: "t1", ID: "u1", Name: "a.txt", Data: []byte("abc")})

	require.NoError(t, err)
	assert.Equal(t, model.ThreadAttachmentView{Ref: "r", FileName: "a.txt", Size: 3, ContentType: "text/plain"}, got)
}

func TestUploadsCompleteReturnsTheStoredView(t *testing.T) {
	t.Parallel()

	stored := agent.StoredAttachment{Ref: "r", FileName: "a.txt", Size: 10, ContentType: "text/plain"}
	usecase := newUsecase(&fakeAgent{}, &fakeFiles{stored: stored})

	got, err := usecase.Uploads.Complete("t1", "u1", "a.txt", 10)

	require.NoError(t, err)
	assert.Equal(t, model.ThreadAttachmentView{Ref: "r", FileName: "a.txt", Size: 10, ContentType: "text/plain"}, got)
}
