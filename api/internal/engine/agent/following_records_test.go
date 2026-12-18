package agent_test

import (
	"errors"
	"testing"

	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/engine/agent"
)

func TestFollowingRecordsGet(t *testing.T) {
	boom := errors.New("store down")
	tests := []struct {
		name     string
		explicit string
		failWith error
		want     string
		wantErr  error
	}{
		{name: "inherited follows the default", want: "full-auto"},
		{name: "explicit keeps itself", explicit: "trusted", want: "trusted"},
		{name: "explicit ignores a failing default", explicit: "trusted", failWith: boom, want: "trusted"},
		{name: "inherited surfaces a failing default", failWith: boom, wantErr: boom},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			w := followingWorld(t, tt.explicit)
			w.defaults.err = tt.failWith

			level, err := followedLevel(t, w)

			requireLevelOrError(t, level, err, tt.want, tt.wantErr)
		})
	}
}

func TestFollowingRecords_SendLaunchesUnderTheFollowedLevel(t *testing.T) {
	tests := []struct {
		name     string
		explicit string
		want     string
	}{
		{name: "inherited", want: "full-auto"},
		{name: "explicit", explicit: "trusted", want: "trusted"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			w := followingWorld(t, tt.explicit)

			_, err := w.agent.Runs().Send(t.Context(), "t1", "hi", uuid.NewString(), "", nil)

			require.NoError(t, err)
			runner, found := agent.StagesOf(w.agent).Live.Table.ByThread("t1")
			require.True(t, found)
			assert.Equal(t, tt.want, runner.LaunchPermissionLevel)
			require.NoError(t, w.agent.Runs().Stop(t.Context(), "t1"))
		})
	}
}

func followingWorld(
	t *testing.T,
	explicit string,
) world {
	t.Helper()
	w := newWorld(t)
	stages := agent.StagesOf(w.agent)
	require.NoError(t, stages.Defaults.Set(t.Context(), "guarded"))
	w.create(t, "t1")
	if explicit != "" {
		require.NoError(t, w.agent.Threads().SetPermissionLevel(t.Context(), "t1", explicit))
	}
	require.NoError(t, stages.Defaults.Set(t.Context(), "full-auto"))
	return w
}

func followedLevel(
	t *testing.T,
	w world,
) (
	level string,
	err error,
) {
	t.Helper()
	record, err := agent.FollowingRecordsOf(w.agent).Get(t.Context(), "t1")
	if err != nil {
		return "", err
	}
	return record.PermissionLevel, nil
}

func requireLevelOrError(
	t *testing.T,
	level string,
	err error,
	want string,
	wantErr error,
) {
	t.Helper()
	if wantErr != nil {
		require.ErrorIs(t, err, wantErr)
		return
	}
	require.NoError(t, err)
	assert.Equal(t, want, level)
}
