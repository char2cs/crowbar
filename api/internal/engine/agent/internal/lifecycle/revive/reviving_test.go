package revive_test

import (
	"context"
	"testing"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/runlive"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/submission"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/thread/table"

	modelrecord "github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/record"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/thread/lease"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/thread/progress"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/lifecycle/internal/fixture/preparefix"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/lifecycle/internal/fixture/resumefix"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/lifecycle/resume"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/lifecycle/revive"
)

type fakeCarrier struct {
	planned  []string
	launched []revive.Request
}

func (c *fakeCarrier) Plan(
	_ context.Context,
	_ modelrecord.Record,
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
	_ lease.Hold,
	_ modelrecord.Record,
	_ string,
	request revive.Request,
) (
	submission.Submission,
	error,
) {
	c.launched = append(c.launched, request)
	return submission.Submission{}, nil
}

func TestReviveLauncherTarget(t *testing.T) {
	record := modelrecord.Record{ID: "t1", ProviderID: "claude"}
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
			records := &preparefix.FakeRecords{Records: map[string]modelrecord.Record{"t1": {ID: "t1", ProviderID: tc.stored}}}
			launcher := revive.NewLauncher[string](
				resumefix.LiveWith(t, tc.Live), progress.NewPhases(resumefix.FakeSnapshots{}),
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
		table.NewTable[runlive.RunnerExit](), progress.NewPhases(resumefix.FakeSnapshots{}),
		resume.NewProvider(&preparefix.FakeRecords{}), carrier,
	)
	_, err := launcher.Launch(
		context.Background(), nil, modelrecord.Record{ID: "t1"}, "codex", revive.Request{RequestID: "q", Text: "hi"},
	)
	require.NoError(t, err)
	require.Equal(t, []string{"codex"}, carrier.planned)
	require.Equal(t, "hi", carrier.launched[0].Text)
}
