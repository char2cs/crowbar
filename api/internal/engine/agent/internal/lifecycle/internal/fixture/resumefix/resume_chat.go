package resumefix

import (
	"context"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/lifecycle/live"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/thread"
)

type FakeSwitcher struct {
	Calls    []string
	RunnerID string
	Err      error
}

func (s *FakeSwitcher) SwitchLocked(
	_ context.Context,
	_ *thread.LiveHold,
	threadID string,
	providerID string,
) (
	string,
	error,
) {
	s.Calls = append(s.Calls, threadID+"/"+providerID)
	return s.RunnerID, s.Err
}

type FakeSnapshots struct{}

func (FakeSnapshots) Touch(
	_ context.Context,
	_ string,
) {
}

func LiveWith(
	t *testing.T,
	runners []model.Runner,
) *live.RunnerLive {
	t.Helper()
	live := thread.NewLiveTable[live.RunnerExit]()
	for _, runner := range runners {
		require.NoError(t, live.Add(runner))
	}
	return live
}
