package attachment_test

import (
	"errors"
	"fmt"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/app/model/threadargument"
	"github.com/char2cs/crowbar/api/internal/app/usecase/thread/attachment"
	"github.com/char2cs/crowbar/api/internal/engine/agent"
)

func TestAttachments(t *testing.T) {
	t.Parallel()

	upload := func(req attachment.UploadRequest) func(attachment.Attachment) error {
		return func(usecase attachment.Attachment) error {
			_, err := usecase.Upload(req)
			return err
		}
	}
	read := func(
		id string,
		name string,
	) func(attachment.Attachment) error {
		return func(usecase attachment.Attachment) error {
			_, _, err := usecase.Get(id, name)
			return err
		}
	}
	abort := func(
		id string,
		uploadID string,
	) func(attachment.Attachment) error {
		return func(usecase attachment.Attachment) error {
			return usecase.Abort(id, uploadID)
		}
	}
	runErrCases(t, []errCase{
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
		{Name: "abort without upload", Run: abort("t1", ""), Fail: threadargument.ErrUploadRequired},
		{Name: "upload without id", Run: upload(attachment.UploadRequest{Thread: "t1", Name: "a"}), Fail: threadargument.ErrUploadRequired},
	})
}

func TestAttachmentsReadReturnsTheFile(t *testing.T) {
	t.Parallel()

	usecase := newService(&fakeEngine{Data: []byte("body")})

	data, contentType, err := usecase.Get("t1", "a.txt")

	require.NoError(t, err)
	assert.Equal(t, []byte("body"), data)
	assert.Equal(t, "text/plain", contentType)
}

var errEngine = errors.New("engine failed")

type fakeEngine struct {
	Err    error
	Calls  []string
	Data   []byte
	Stored agent.StoredAttachment
}

func (f *fakeEngine) record(
	format string,
	args ...any,
) error {
	f.Calls = append(f.Calls, fmt.Sprintf(format, args...))
	return f.Err
}

func (f *fakeEngine) Upload(
	threadID string,
	uploadID string,
	originalName string,
	data []byte,
) (
	agent.StoredAttachment,
	error,
) {
	return f.Stored, f.record("upload %s %s %s %d", threadID, uploadID, originalName, len(data))
}

func (f *fakeEngine) Get(
	threadID string,
	fileName string,
) (
	[]byte,
	string,
	error,
) {
	return f.Data, "text/plain", f.record("read %s %s", threadID, fileName)
}

func (f *fakeEngine) Abort(
	threadID string,
	uploadID string,
) error {
	return f.record("abort %s %s", threadID, uploadID)
}

func newService(
	fake *fakeEngine,
) attachment.Attachment {
	return attachment.New(fake)
}

type errCase struct {
	Name  string
	Run   func(attachment.Attachment) error
	Fail  error
	Calls []string
}

func runErrCases(
	t *testing.T,
	cases []errCase,
) {
	t.Helper()
	for _, tc := range cases {
		t.Run(tc.Name, func(t *testing.T) {
			t.Parallel()

			checkCase(t, tc)
		})
	}
}

func checkCase(
	t *testing.T,
	tc errCase,
) {
	t.Helper()
	fake := &fakeEngine{}
	err := tc.Run(newService(fake))
	if tc.Fail != nil {
		require.ErrorIs(t, err, tc.Fail)
		assert.Empty(t, fake.Calls)
		return
	}
	require.NoError(t, err)
	assert.Equal(t, tc.Calls, fake.Calls)

	failing := &fakeEngine{Err: errEngine}
	require.ErrorIs(t, tc.Run(newService(failing)), errEngine)
}
