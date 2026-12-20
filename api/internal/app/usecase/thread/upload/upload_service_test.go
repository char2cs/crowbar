package upload_test

import (
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/app/model/threadargument"
	"github.com/char2cs/crowbar/api/internal/app/usecase/thread"
	"github.com/char2cs/crowbar/api/internal/app/usecase/thread/attachment"
	"github.com/char2cs/crowbar/api/internal/app/usecase/thread/internal/spy"
	uploadpkg "github.com/char2cs/crowbar/api/internal/app/usecase/thread/upload"
)

func TestUploads(t *testing.T) {
	t.Parallel()

	begin := func(
		id string,
		uploadID string,
		name string,
	) func(thread.Usecase) error {
		return func(usecase thread.Usecase) error {
			_, err := usecase.Uploads.Begin(id, uploadID, name, 10)
			return err
		}
	}
	appendChunk := func(
		id string,
		uploadID string,
		offset int64,
	) func(thread.Usecase) error {
		return func(usecase thread.Usecase) error {
			_, err := usecase.Uploads.Append(id, uploadID, offset, strings.NewReader("abc"))
			return err
		}
	}
	complete := func(
		id string,
		uploadID string,
		name string,
	) func(thread.Usecase) error {
		return func(usecase thread.Usecase) error {
			_, err := usecase.Uploads.Complete(id, uploadID, name, 10)
			return err
		}
	}
	spy.RunErrCases(t, []spy.ErrCase{
		{Name: "begin", Run: begin("t1", "u1", "a.txt"), Calls: []string{"begin t1 u1 a.txt 10"}},
		{Name: "begin without thread", Run: begin("", "u1", "a.txt"), Fail: threadargument.ErrThreadRequired},
		{Name: "append", Run: appendChunk("t1", "u1", 4), Calls: []string{"append t1 u1 4"}},
		{Name: "append without thread", Run: appendChunk("", "u1", 0), Fail: threadargument.ErrThreadRequired},
		{Name: "complete", Run: complete("t1", "u1", "a.txt"), Calls: []string{"complete t1 u1 a.txt 10"}},
		{Name: "complete without thread", Run: complete("", "u1", "a.txt"), Fail: threadargument.ErrThreadRequired},
	})
}

func TestUploadsReturnTheNextOffset(t *testing.T) {
	t.Parallel()

	usecase := spy.NewUsecase(&spy.Agent{}, &spy.Files{})

	started, beginErr := usecase.Uploads.Begin("t1", "u1", "a.txt", 10)
	next, appendErr := usecase.Uploads.Append("t1", "u1", 4, strings.NewReader("abc"))

	require.NoError(t, beginErr)
	require.NoError(t, appendErr)
	assert.Equal(t, int64(10), started)
	assert.Equal(t, int64(7), next)
}

func TestUploadsRejectIncompleteRequests(t *testing.T) {
	t.Parallel()

	upload := func(req attachment.UploadRequest) func(thread.Usecase) error {
		return func(usecase thread.Usecase) error {
			_, err := usecase.Attachments.Upload(req)
			return err
		}
	}
	begin := func(
		uploadID string,
		name string,
	) func(thread.Usecase) error {
		return func(usecase thread.Usecase) error {
			_, err := usecase.Uploads.Begin("t1", uploadID, name, 1)
			return err
		}
	}
	appendAt := func(
		uploadID string,
		offset int64,
	) func(thread.Usecase) error {
		return func(usecase thread.Usecase) error {
			_, err := usecase.Uploads.Append("t1", uploadID, offset, strings.NewReader("x"))
			return err
		}
	}
	abort := func(uploadID string) func(thread.Usecase) error {
		return func(usecase thread.Usecase) error {
			return usecase.Attachments.Abort("t1", uploadID)
		}
	}
	spy.RunErrCases(t, []spy.ErrCase{
		{Name: "upload without id", Run: upload(attachment.UploadRequest{Thread: "t1", Name: "a"}), Fail: threadargument.ErrUploadRequired},
		{Name: "begin without upload", Run: begin("", "a"), Fail: threadargument.ErrUploadRequired},
		{Name: "begin without name", Run: begin("u1", ""), Fail: threadargument.ErrUploadRequired},
		{Name: "append without upload", Run: appendAt("", 0), Fail: threadargument.ErrUploadRequired},
		{Name: "append at a negative offset", Run: appendAt("u1", -1), Fail: uploadpkg.ErrOffsetInvalid},
		{Name: "abort without upload", Run: abort(""), Fail: threadargument.ErrUploadRequired},
	})
}
