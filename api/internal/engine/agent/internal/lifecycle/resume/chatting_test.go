package resume_test

import (
	"context"
	"errors"
	"testing"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/thread/exclusion"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/record"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/thread/lease"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/thread/progress"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/lifecycle/resume"
)

func TestResumeChatResume(t *testing.T) {
	tests := []struct {
		name       string
		Live       []model.Runner
		switcher   *resume.FakeSwitcher
		providerID string
		state      string
		wantRunner string
		wantCalls  []string
		wantErr    bool
	}{
		{
			name: "already live", Live: []model.Runner{{ID: "r0", CurrentChatID: "t1"}},
			switcher: &resume.FakeSwitcher{}, providerID: "codex", wantRunner: "r0",
		},
		{
			name: "restarts the last provider", switcher: &resume.FakeSwitcher{RunnerID: "r9"}, providerID: "codex",
			wantRunner: "r9", wantCalls: []string{"t1/codex"},
		},
		{name: "a failed thread waits for Retry", switcher: &resume.FakeSwitcher{}, providerID: "codex", state: record.StateFailed, wantErr: true},
		{name: "no provider recorded", switcher: &resume.FakeSwitcher{}, wantErr: true},
		{name: "switch fails", switcher: &resume.FakeSwitcher{Err: errors.New("x")}, providerID: "codex", wantErr: true, wantCalls: []string{"t1/codex"}},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			records := &resume.FakeRecords{Records: map[string]record.Record{"t1": {ID: "t1", ProviderID: tc.providerID, State: tc.state}}}
			chat := resume.NewChat(
				lease.NewHolds(exclusion.NewLocks(), exclusion.NewParks()),
				progress.NewPhases(resume.FakeSnapshots{}),
				resume.LiveWith(t, tc.Live),
				resume.NewProvider(records),
				tc.switcher.SwitchLocked,
				records,
			)
			got, err := chat.Resume(context.Background(), "t1")
			require.Equal(t, tc.wantErr, err != nil)
			require.Equal(t, tc.wantRunner, got)
			require.Equal(t, tc.wantCalls, tc.switcher.Calls)
		})
	}
}
