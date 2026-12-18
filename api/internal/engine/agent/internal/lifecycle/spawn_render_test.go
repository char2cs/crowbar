package lifecycle_test

import (
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/lifecycle"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/thread/record"
)

type fakeHookURL struct{}

func (fakeHookURL) Read(
	home string,
) (
	string,
	error,
) {
	return "http://" + home, nil
}

type fakePromptTexts struct{}

func (fakePromptTexts) HandoffPointer() string {
	return "pointer"
}

func (fakePromptTexts) CapabilitiesInstruction() string {
	return "capabilities"
}

type fakeTokens struct{}

func (fakeTokens) MintRunner(
	runnerID string,
) string {
	return "run-" + runnerID
}

func (fakeTokens) MintRelay(
	relayID string,
) string {
	return "relay-" + relayID
}

func TestSpawnRenderRender(t *testing.T) {
	cfg := lifecycle.SpawnConfig{Home: t.TempDir(), DaemonHost: "127.0.0.1:1", CrowbarBin: "crowbar"}
	tests := []struct {
		name       string
		in         lifecycle.SpawnContext
		wantInject bool
		wantRelay  string
	}{
		{
			name:       "fresh spawn injects context",
			in:         lifecycle.SpawnContext{RunnerID: "r1", RelayID: "rl", Threads: "threads"},
			wantInject: true,
			wantRelay:  "relay-rl",
		},
		{name: "plain resume injects nothing", in: lifecycle.SpawnContext{RunnerID: "r1", Resuming: true}},
		{
			name:       "resume with a carried conversation injects",
			in:         lifecycle.SpawnContext{RunnerID: "r1", Resuming: true, Conversation: "history"},
			wantInject: true,
		},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			tc.in.Record = record.Record{ID: "t1", SpaceID: "sp"}
			tc.in.WorkDir = t.TempDir()
			tctx, inject := lifecycle.NewSpawnRender(cfg, fakeTokens{}, fakePaths{}, fakeHookURL{}, fakePromptTexts{}).Render(tc.in)
			require.Equal(t, tc.wantInject, inject)
			require.Equal(t, "run-r1", tctx.RunnerToken)
			require.Equal(t, tc.wantRelay, tctx.RelayToken)
			require.Equal(t, "t1", tctx.ChatID)
		})
	}
}
