package thread_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/app/usecase/thread"
)

func TestAttachments(t *testing.T) {
	t.Parallel()

	upload := func(req thread.UploadRequest) func(thread.Usecase) error {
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
	runErrCases(t, []errCase{
		{
			name:  "upload",
			run:   upload(thread.UploadRequest{Thread: "t1", ID: "u1", Name: "a.txt", Data: []byte("abc")}),
			calls: []string{"upload t1 u1 a.txt 3"},
		},
		{
			name:  "upload without a file name",
			run:   upload(thread.UploadRequest{Thread: "t1", ID: "u1", Data: []byte("abc")}),
			calls: []string{"upload t1 u1  3"},
		},
		{name: "upload without thread", run: upload(thread.UploadRequest{ID: "u1", Name: "a"}), fail: thread.ErrThreadRequired},
		{name: "read", run: read("t1", "a.txt"), calls: []string{"read t1 a.txt"}},
		{name: "read without thread", run: read("", "a.txt"), fail: thread.ErrThreadRequired},
		{name: "read without file", run: read("t1", ""), fail: thread.ErrFileRequired},
		{name: "abort", run: abort("t1", "u1"), calls: []string{"abort t1 u1"}},
		{name: "abort without thread", run: abort("", "u1"), fail: thread.ErrThreadRequired},
	})
}

func TestAttachmentsReadReturnsTheFile(t *testing.T) {
	t.Parallel()

	usecase := newUsecase(&fakeAgent{}, &fakeFiles{data: []byte("body")})

	data, contentType, err := usecase.Attachments.Get("t1", "a.txt")

	require.NoError(t, err)
	assert.Equal(t, []byte("body"), data)
	assert.Equal(t, "text/plain", contentType)
}
