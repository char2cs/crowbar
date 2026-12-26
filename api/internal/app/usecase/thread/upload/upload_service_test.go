package upload_test

import (
	"errors"
	"fmt"
	"io"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/app/model/threadargument"
	uploadpkg "github.com/char2cs/crowbar/api/internal/app/usecase/thread/upload"
	"github.com/char2cs/crowbar/api/internal/engine/agent"
)

func TestUploads(t *testing.T) {
	t.Parallel()

	begin := func(
		id string,
		uploadID string,
		name string,
	) func(uploadpkg.Upload) error {
		return func(usecase uploadpkg.Upload) error {
			_, err := usecase.Begin(id, uploadID, name, 10)
			return err
		}
	}
	appendChunk := func(
		id string,
		uploadID string,
		offset int64,
	) func(uploadpkg.Upload) error {
		return func(usecase uploadpkg.Upload) error {
			_, err := usecase.Append(id, uploadID, offset, strings.NewReader("abc"))
			return err
		}
	}
	complete := func(
		id string,
		uploadID string,
		name string,
	) func(uploadpkg.Upload) error {
		return func(usecase uploadpkg.Upload) error {
			_, err := usecase.Complete(id, uploadID, name, 10)
			return err
		}
	}
	runErrCases(t, []errCase{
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

	usecase := newService(&fakeEngine{})

	started, beginErr := usecase.Begin("t1", "u1", "a.txt", 10)
	next, appendErr := usecase.Append("t1", "u1", 4, strings.NewReader("abc"))

	require.NoError(t, beginErr)
	require.NoError(t, appendErr)
	assert.Equal(t, int64(10), started)
	assert.Equal(t, int64(7), next)
}

func TestUploadsRejectIncompleteRequests(t *testing.T) {
	t.Parallel()

	begin := func(
		uploadID string,
		name string,
	) func(uploadpkg.Upload) error {
		return func(usecase uploadpkg.Upload) error {
			_, err := usecase.Begin("t1", uploadID, name, 1)
			return err
		}
	}
	appendAt := func(
		uploadID string,
		offset int64,
	) func(uploadpkg.Upload) error {
		return func(usecase uploadpkg.Upload) error {
			_, err := usecase.Append("t1", uploadID, offset, strings.NewReader("x"))
			return err
		}
	}
	runErrCases(t, []errCase{
		{Name: "begin without upload", Run: begin("", "a"), Fail: threadargument.ErrUploadRequired},
		{Name: "begin without name", Run: begin("u1", ""), Fail: threadargument.ErrUploadRequired},
		{Name: "append without upload", Run: appendAt("", 0), Fail: threadargument.ErrUploadRequired},
		{Name: "append at a negative offset", Run: appendAt("u1", -1), Fail: uploadpkg.ErrOffsetInvalid},
	})
}

var errEngine = errors.New("engine failed")

type fakeEngine struct {
	Err    error
	Calls  []string
	Stored agent.StoredAttachment
}

func (f *fakeEngine) record(
	format string,
	args ...any,
) error {
	f.Calls = append(f.Calls, fmt.Sprintf(format, args...))
	return f.Err
}

func (f *fakeEngine) Begin(
	threadID string,
	uploadID string,
	originalName string,
	size int64,
) (
	int64,
	error,
) {
	return size, f.record("begin %s %s %s %d", threadID, uploadID, originalName, size)
}

func (f *fakeEngine) Append(
	threadID string,
	uploadID string,
	offset int64,
	chunk io.Reader,
) (
	int64,
	error,
) {
	body, _ := io.ReadAll(chunk)
	return offset + int64(len(body)), f.record("append %s %s %d", threadID, uploadID, offset)
}

func (f *fakeEngine) Complete(
	threadID string,
	uploadID string,
	originalName string,
	size int64,
) (
	agent.StoredAttachment,
	error,
) {
	return f.Stored, f.record("complete %s %s %s %d", threadID, uploadID, originalName, size)
}

func newService(
	fake *fakeEngine,
) uploadpkg.Upload {
	return uploadpkg.New(fake)
}

type errCase struct {
	Name  string
	Run   func(uploadpkg.Upload) error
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
