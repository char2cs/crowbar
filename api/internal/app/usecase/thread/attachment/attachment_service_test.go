package attachment_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/app/model/threadargument"
	"github.com/char2cs/crowbar/api/internal/app/usecase/thread"
	"github.com/char2cs/crowbar/api/internal/app/usecase/thread/attachment"
	"github.com/char2cs/crowbar/api/internal/app/usecase/thread/internal/spy"
)

func TestAttachments(t *testing.T) {
	t.Parallel()

	upload := func(req attachment.UploadRequest) func(thread.Usecase) error {
		return func(usecase thread.Usecase) error {
			_, err := usecase.Attachments.Upload(req)
			return err
		}
	}
	read := func(
		id string,
		name string,
	) func(thread.Usecase) error {
		return func(usecase thread.Usecase) error {
			_, _, err := usecase.Attachments.Get(id, name)
			return err
		}
	}
	abort := func(
		id string,
		uploadID string,
	) func(thread.Usecase) error {
		return func(usecase thread.Usecase) error {
			return usecase.Attachments.Abort(id, uploadID)
		}
	}
	spy.RunErrCases(t, []spy.ErrCase{
		{
			Name:  "upload",
			Run:   upload(attachment.UploadRequest{Thread: "t1", ID: "u1", Name: "a.txt", Data: []byte("abc")}),
			Calls: []string{"upload t1 u1 a.txt 3"},
		},
		{
			Name:  "upload without a file name",
			Run:   upload(attachment.UploadRequest{Thread: "t1", ID: "u1", Data: []byte("abc")}),
			Calls: []string{"upload t1 u1  3"},
		},
		{Name: "upload without thread", Run: upload(attachment.UploadRequest{ID: "u1", Name: "a"}), Fail: threadargument.ErrThreadRequired},
		{Name: "read", Run: read("t1", "a.txt"), Calls: []string{"read t1 a.txt"}},
		{Name: "read without thread", Run: read("", "a.txt"), Fail: threadargument.ErrThreadRequired},
		{Name: "read without file", Run: read("t1", ""), Fail: attachment.ErrFileRequired},
		{Name: "abort", Run: abort("t1", "u1"), Calls: []string{"abort t1 u1"}},
		{Name: "abort without thread", Run: abort("", "u1"), Fail: threadargument.ErrThreadRequired},
	})
}

func TestAttachmentsReadReturnsTheFile(t *testing.T) {
	t.Parallel()

	usecase := spy.NewUsecase(&spy.Agent{}, &spy.Files{Data: []byte("body")})

	data, contentType, err := usecase.Attachments.Get("t1", "a.txt")

	require.NoError(t, err)
	assert.Equal(t, []byte("body"), data)
	assert.Equal(t, "text/plain", contentType)
}
