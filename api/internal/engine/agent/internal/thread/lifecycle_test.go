package thread_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/record"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/thread"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/thread/creator"
)

func quietSpec() creator.Spec {
	in := spec()
	in.Prompt = ""
	return in
}

func TestThreadLifecycle_MovesAThreadThroughItsStates(t *testing.T) {
	tests := []struct {
		name  string
		steps func(
			t *testing.T,
			threads *thread.Thread,
		) record.Record
		want string
	}{
		{
			name: "created thread is pending",
			steps: func(
				t *testing.T,
				threads *thread.Thread,
			) record.Record {
				t.Helper()
				got, err := threads.Create(t.Context(), quietSpec())
				require.NoError(t, err)
				return got
			},
			want: record.StatePending,
		},
		{
			name: "started thread is ready",
			steps: func(
				t *testing.T,
				threads *thread.Thread,
			) record.Record {
				t.Helper()
				_, err := threads.Create(t.Context(), quietSpec())
				require.NoError(t, err)
				got, err := threads.Start(t.Context(), threadID)
				require.NoError(t, err)
				return got
			},
			want: record.StateReady,
		},
		{
			name: "failed thread is failed",
			steps: func(
				t *testing.T,
				threads *thread.Thread,
			) record.Record {
				t.Helper()
				_, err := threads.Create(t.Context(), quietSpec())
				require.NoError(t, err)
				got, err := threads.Fail(t.Context(), threadID, "boom")
				require.NoError(t, err)
				return got
			},
			want: record.StateFailed,
		},
		{
			name: "retried thread is pending again",
			steps: func(
				t *testing.T,
				threads *thread.Thread,
			) record.Record {
				t.Helper()
				_, err := threads.Create(t.Context(), quietSpec())
				require.NoError(t, err)
				_, err = threads.Fail(t.Context(), threadID, "boom")
				require.NoError(t, err)
				got, err := threads.Retry(t.Context(), threadID)
				require.NoError(t, err)
				return got
			},
			want: record.StatePending,
		},
		{
			name: "recovered thread whose create was open is failed",
			steps: func(
				t *testing.T,
				threads *thread.Thread,
			) record.Record {
				t.Helper()
				_, err := threads.Create(t.Context(), quietSpec())
				require.NoError(t, err)
				require.NoError(t, threads.Recover(t.Context()))
				got, err := threads.Get(t.Context(), threadID)
				require.NoError(t, err)
				return got
			},
			want: record.StateFailed,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := tt.steps(t, newThreads(t, false, nil))

			assert.Equal(t, tt.want, record.StateOf(got))
		})
	}
}

func TestThreadMint_ReturnsTheExistingThreadOnTheSecondCall(t *testing.T) {
	threads := newThreads(t, false, nil)

	first, err := threads.Mint(t.Context(), quietSpec())
	require.NoError(t, err)
	second, err := threads.Mint(t.Context(), quietSpec())

	require.NoError(t, err)
	assert.Equal(t, first.ID, second.ID)
}
