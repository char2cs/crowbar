package lifecycle_test

import (
	"context"
	"errors"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/lifecycle"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/session"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/thread/hold"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/thread/phase"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/thread/record"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/thread/table"
)

type fakeSwitcher struct {
	calls    []string
	runnerID string
	err      error
}

func (s *fakeSwitcher) SwitchLocked(
	_ context.Context,
	_ *hold.Hold,
	threadID string,
	providerID string,
) (
	string,
	error,
) {
	s.calls = append(s.calls, threadID+"/"+providerID)
	return s.runnerID, s.err
}

type fakeSnapshots struct{}

func (fakeSnapshots) Touch(
	_ context.Context,
	_ string,
) {
}

func liveWith(
	t *testing.T,
	runners []session.Runner,
) *lifecycle.RunnerLive {
	t.Helper()
	live := table.NewTable[lifecycle.RunnerExit]()
	for _, runner := range runners {
		require.NoError(t, live.Add(runner))
	}
	return live
}

func TestResumeChatResume(t *testing.T) {
	tests := []struct {
		name       string
		live       []session.Runner
		switcher   *fakeSwitcher
		providerID string
		wantRunner string
		wantCalls  []string
		wantErr    bool
	}{
		{
			name: "already live", live: []session.Runner{{ID: "r0", CurrentChatID: "t1"}},
			switcher: &fakeSwitcher{}, providerID: "codex", wantRunner: "r0",
		},
		{
			name: "restarts the last provider", switcher: &fakeSwitcher{runnerID: "r9"}, providerID: "codex",
			wantRunner: "r9", wantCalls: []string{"t1/codex"},
		},
		{name: "no provider recorded", switcher: &fakeSwitcher{}, wantErr: true},
		{name: "switch fails", switcher: &fakeSwitcher{err: errors.New("x")}, providerID: "codex", wantErr: true, wantCalls: []string{"t1/codex"}},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			records := &fakeRecords{records: map[string]record.Record{"t1": {ID: "t1", ProviderID: tc.providerID}}}
			chat := lifecycle.NewResumeChat(
				hold.NewHolds(hold.NewLocks(), hold.NewParks()),
				phase.NewPhases(fakeSnapshots{}),
				liveWith(t, tc.live),
				lifecycle.NewResumeProvider(records),
				tc.switcher,
			)
			got, err := chat.Resume(context.Background(), "t1")
			require.Equal(t, tc.wantErr, err != nil)
			require.Equal(t, tc.wantRunner, got)
			require.Equal(t, tc.wantCalls, tc.switcher.calls)
		})
	}
}
