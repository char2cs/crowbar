package feed_test

import (
	"errors"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/snapshot/feed"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/snapshot/frame"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/snapshot/internal/fixture/feedfix"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/transcript"
)

type failingBlobs struct {
	Err error
}

func (f failingBlobs) Get(
	string,
) (
	[]byte,
	error,
) {
	return nil, f.Err
}

func requireOutcome(
	t *testing.T,
	err error,
	wantErr error,
) {
	t.Helper()
	if wantErr != nil {
		require.ErrorIs(t, err, wantErr)
		return
	}
	require.NoError(t, err)
}

func TestFeedBlobReadsARefOfAKnownThread(t *testing.T) {
	ref := "sha256:" + strings.Repeat("ab", 32)
	absent := "sha256:" + strings.Repeat("0", 64)
	short := strings.TrimPrefix(ref, "sha256:")
	upper := "sha256:" + strings.Repeat("AB", 32)
	tests := []struct {
		name     string
		threadID string
		ref      string
		wantErr  error
	}{
		{"a stored ref", "t1", ref, nil},
		{"an unknown thread", "nope", ref, frame.ErrThreadNotFound},
		{"a ref nothing is stored under", "t1", absent, frame.ErrBlobNotFound},
		{"a ref without its prefix", "t1", short, transcript.ErrProblemInvalidArgument},
		{"an uppercase digest", "t1", upper, transcript.ErrProblemInvalidArgument},
		{"a short digest", "t1", "sha256:ab", transcript.ErrProblemInvalidArgument},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			feed := feed.NewFeed(
				&feedfix.FakeThreads{StubbedPresent: map[string]bool{"t1": true}},
				&feedfix.FakeLedger{},
				feedfix.FakeBlobs{Data: map[string][]byte{ref: []byte(`{"command":"ls"}`)}},
				feedfix.FakeDrafts{},
			)

			got, err := feed.Blob(t.Context(), tc.threadID, tc.ref)

			requireOutcome(t, err, tc.wantErr)
			assert.Equal(t, tc.wantErr == nil, len(got) > 0)
		})
	}
}

func TestFeedBlobStoreFailureIsWrapped(t *testing.T) {
	boom := errors.New("disk gone")
	feed := feed.NewFeed(
		&feedfix.FakeThreads{StubbedPresent: map[string]bool{"t1": true}},
		&feedfix.FakeLedger{},
		failingBlobs{Err: boom},
		feedfix.FakeDrafts{},
	)

	_, err := feed.Blob(t.Context(), "t1", "sha256:"+strings.Repeat("a", 64))

	require.ErrorIs(t, err, boom)
}
