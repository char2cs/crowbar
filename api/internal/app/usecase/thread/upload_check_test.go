package thread_test

import (
	"strings"
	"testing"

	"github.com/char2cs/crowbar/api/internal/app/usecase/thread"
)

func TestUploadsRejectIncompleteRequests(t *testing.T) {
	t.Parallel()

	upload := func(req thread.UploadRequest) func(thread.Usecase) error {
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
	runErrCases(t, []errCase{
		{name: "upload without id", run: upload(thread.UploadRequest{Thread: "t1", Name: "a"}), fail: thread.ErrUploadRequired},
		{name: "upload without name", run: upload(thread.UploadRequest{Thread: "t1", ID: "u1"}), fail: thread.ErrUploadRequired},
		{name: "begin without upload", run: begin("", "a"), fail: thread.ErrUploadRequired},
		{name: "begin without name", run: begin("u1", ""), fail: thread.ErrUploadRequired},
		{name: "append without upload", run: appendAt("", 0), fail: thread.ErrUploadRequired},
		{name: "append at a negative offset", run: appendAt("u1", -1), fail: thread.ErrOffsetInvalid},
		{name: "abort without upload", run: abort(""), fail: thread.ErrUploadRequired},
	})
}
