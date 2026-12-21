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

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/lifecycle/internal/fixture/preparefix"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/lifecycle/internal/fixture/resumefix"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/lifecycle/resume"
)

func TestResumeChatResume(t *testing.T) {
	tests := []struct {
		name       string
		Live       []model.Runner
		switcher   *resumefix.FakeSwitcher
		providerID string
		wantRunner string
		wantCalls  []string
		wantErr    bool
	}{
		{
			name: "already live", Live: []model.Runner{{ID: "r0", CurrentChatID: "t1"}},
			switcher: &resumefix.FakeSwitcher{}, providerID: "codex", wantRunner: "r0",
		},
		{
			name: "restarts the last provider", switcher: &resumefix.FakeSwitcher{RunnerID: "r9"}, providerID: "codex",
			wantRunner: "r9", wantCalls: []string{"t1/codex"},
		},
		{name: "no provider recorded", switcher: &resumefix.FakeSwitcher{}, wantErr: true},
		{name: "switch fails", switcher: &resumefix.FakeSwitcher{Err: errors.New("x")}, providerID: "codex", wantErr: true, wantCalls: []string{"t1/codex"}},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			records := &preparefix.FakeRecords{Records: map[string]record.Record{"t1": {ID: "t1", ProviderID: tc.providerID}}}
			chat := resume.NewChat(
				lease.NewHolds(exclusion.NewLocks(), exclusion.NewParks()),
				progress.NewPhases(resumefix.FakeSnapshots{}),
				resumefix.LiveWith(t, tc.Live),
				resume.NewProvider(records),
				tc.switcher,
			)
			got, err := chat.Resume(context.Background(), "t1")
			require.Equal(t, tc.wantErr, err != nil)
			require.Equal(t, tc.wantRunner, got)
			require.Equal(t, tc.wantCalls, tc.switcher.Calls)
		})
	}
}
