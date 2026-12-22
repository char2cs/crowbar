package provider

import (
	"context"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/runnerexit"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/thread/lease"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/thread/table"
)

type FakeSwitcher struct {
	Calls    []string
	RunnerID string
	Err      error
}

func (s *FakeSwitcher) SwitchLocked(
	_ context.Context,
	_ lease.Hold,
	threadID string,
	providerID string,
) (
	string,
	error,
) {
	s.Calls = append(s.Calls, threadID+"/"+providerID)
	return s.RunnerID, s.Err
}

func LiveWith(
	t *testing.T,
	runners []model.Runner,
) table.Table[runnerexit.Exit] {
	t.Helper()
	live := table.NewTable[runnerexit.Exit]()
	for _, runner := range runners {
		require.NoError(t, live.Add(runner))
	}
	return live
}

type FakeSnapshots struct{}

func (FakeSnapshots) Touch(
	_ context.Context,
	_ string,
) {
}

func RequireFailure(
	t *testing.T,
	err error,
	text string,
) {
	t.Helper()
	if text == "" {
		require.NoError(t, err)
		return
	}
	require.ErrorContains(t, err, text)
}
