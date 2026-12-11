package thread_test

import (
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/app/usecase/thread"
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
	runErrCases(t, []errCase{
		{name: "begin", run: begin("t1", "u1", "a.txt"), calls: []string{"begin t1 u1 a.txt 10"}},
		{name: "begin without thread", run: begin("", "u1", "a.txt"), fail: thread.ErrThreadRequired},
		{name: "append", run: appendChunk("t1", "u1", 4), calls: []string{"append t1 u1 4"}},
		{name: "append without thread", run: appendChunk("", "u1", 0), fail: thread.ErrThreadRequired},
		{name: "complete", run: complete("t1", "u1", "a.txt"), calls: []string{"complete t1 u1 a.txt 10"}},
		{name: "complete without thread", run: complete("", "u1", "a.txt"), fail: thread.ErrThreadRequired},
	})
}

func TestUploadsReturnTheNextOffset(t *testing.T) {
	t.Parallel()

	usecase := newUsecase(&fakeAgent{}, &fakeFiles{})

	started, beginErr := usecase.Uploads.Begin("t1", "u1", "a.txt", 10)
	next, appendErr := usecase.Uploads.Append("t1", "u1", 4, strings.NewReader("abc"))

	require.NoError(t, beginErr)
	require.NoError(t, appendErr)
	assert.Equal(t, int64(10), started)
	assert.Equal(t, int64(7), next)
}
