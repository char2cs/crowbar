package lifecycle_test

import (
	"context"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/domain"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/lifecycle"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/thread"
)

type fakeCarrier struct {
	planned  []string
	launched []lifecycle.ReviveRequest
}

func (c *fakeCarrier) Plan(
	_ context.Context,
	_ thread.Record,
	providerID string,
) (
	string,
	error,
) {
	c.planned = append(c.planned, providerID)
	return "delivery-" + providerID, nil
}

func (c *fakeCarrier) Launch(
	_ context.Context,
	_ *thread.LiveHold,
	_ thread.Record,
	_ string,
	request lifecycle.ReviveRequest,
) (
	domain.AgentPromptSubmission,
	error,
) {
	c.launched = append(c.launched, request)
	return domain.AgentPromptSubmission{}, nil
}

func TestReviveLauncherTarget(t *testing.T) {
	record := thread.Record{ID: "t1", ProviderID: "claude"}
	liveClaude := []model.Runner{{ID: "r1", ProviderID: "claude", CurrentChatID: "t1"}}
	tests := []struct {
		name       string
		live       []model.Runner
		staged     string
		stored     string
		wantTarget string
		wantLaunch bool
		wantErr    bool
	}{
		{name: "staged provider differs", live: liveClaude, staged: "codex", wantTarget: "codex", wantLaunch: true},
		{name: "live and unchanged", live: liveClaude, staged: "claude"},
		{name: "dormant revives the last provider", stored: "claude", wantTarget: "claude", wantLaunch: true},
		{name: "dormant with no provider recorded", wantErr: true},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			records := &fakeRecords{records: map[string]thread.Record{"t1": {ID: "t1", ProviderID: tc.stored}}}
			launcher := lifecycle.NewReviveLauncher[string](
				liveWith(t, tc.live), thread.NewLivePhases(fakeSnapshots{}),
				lifecycle.NewResumeProvider(records), &fakeCarrier{},
			)
			target, launch, err := launcher.Target(context.Background(), record, tc.staged)
			require.Equal(t, tc.wantErr, err != nil)
			require.Equal(t, tc.wantTarget, target)
			require.Equal(t, tc.wantLaunch, launch)
		})
	}
}

func TestReviveLauncherLaunch(t *testing.T) {
	carrier := &fakeCarrier{}
	launcher := lifecycle.NewReviveLauncher[string](
		thread.NewLiveTable[lifecycle.RunnerExit](), thread.NewLivePhases(fakeSnapshots{}),
		lifecycle.NewResumeProvider(&fakeRecords{}), carrier,
	)
	_, err := launcher.Launch(
		context.Background(), nil, thread.Record{ID: "t1"}, "codex", lifecycle.ReviveRequest{RequestID: "q", Text: "hi"},
	)
	require.NoError(t, err)
	require.Equal(t, []string{"codex"}, carrier.planned)
	require.Equal(t, "hi", carrier.launched[0].Text)
}
