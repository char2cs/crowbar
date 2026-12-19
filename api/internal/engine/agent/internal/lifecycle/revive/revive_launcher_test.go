package revive_test

import (
	"context"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/lifecycle/internal/fixture/preparefix"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/lifecycle/internal/fixture/resumefix"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/lifecycle/live"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/lifecycle/resume"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/lifecycle/revive"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/thread"
)

type fakeCarrier struct {
	planned  []string
	launched []revive.Request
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
	request revive.Request,
) (
	model.AgentPromptSubmission,
	error,
) {
	c.launched = append(c.launched, request)
	return model.AgentPromptSubmission{}, nil
}

func TestReviveLauncherTarget(t *testing.T) {
	record := thread.Record{ID: "t1", ProviderID: "claude"}
	liveClaude := []model.Runner{{ID: "r1", ProviderID: "claude", CurrentChatID: "t1"}}
	tests := []struct {
		name       string
		Live       []model.Runner
		staged     string
		stored     string
		wantTarget string
		wantLaunch bool
		wantErr    bool
	}{
		{name: "staged provider differs", Live: liveClaude, staged: "codex", wantTarget: "codex", wantLaunch: true},
		{name: "live and unchanged", Live: liveClaude, staged: "claude"},
		{name: "dormant revives the last provider", stored: "claude", wantTarget: "claude", wantLaunch: true},
		{name: "dormant with no provider recorded", wantErr: true},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			records := &preparefix.FakeRecords{Records: map[string]thread.Record{"t1": {ID: "t1", ProviderID: tc.stored}}}
			launcher := revive.NewLauncher[string](
				resumefix.LiveWith(t, tc.Live), thread.NewLivePhases(resumefix.FakeSnapshots{}),
				resume.NewProvider(records), &fakeCarrier{},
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
	launcher := revive.NewLauncher[string](
		thread.NewLiveTable[live.RunnerExit](), thread.NewLivePhases(resumefix.FakeSnapshots{}),
		resume.NewProvider(&preparefix.FakeRecords{}), carrier,
	)
	_, err := launcher.Launch(
		context.Background(), nil, thread.Record{ID: "t1"}, "codex", revive.Request{RequestID: "q", Text: "hi"},
	)
	require.NoError(t, err)
	require.Equal(t, []string{"codex"}, carrier.planned)
	require.Equal(t, "hi", carrier.launched[0].Text)
}
