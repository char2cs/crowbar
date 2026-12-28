package render_test

import (
	"testing"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/record"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/spawn/environment"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/lifecycle/render"
)

func TestSpawnRenderRender(t *testing.T) {
	cfg := environment.Config{Home: t.TempDir(), DaemonHost: "127.0.0.1:1", CrowbarBin: "crowbar"}
	tests := []struct {
		name       string
		in         environment.Context
		wantInject bool
		wantRelay  string
		want       string
	}{
		{
			name:       "fresh spawn tells of the tools and of the chats they read",
			in:         environment.Context{RunnerID: "r1", RelayID: "rl", Tools: true, Threads: "threads"},
			wantInject: true,
			wantRelay:  "relay-rl",
			want:       "capabilities\n\nthreads",
		},
		{name: "fresh spawn without tools has nothing to say", in: environment.Context{RunnerID: "r1", Threads: "threads"}},
		{
			name:       "fresh spawn without tools still hands a conversation over",
			in:         environment.Context{RunnerID: "r1", Threads: "threads", Conversation: "history"},
			wantInject: true,
			want:       "history",
		},
		{name: "plain resume injects nothing", in: environment.Context{RunnerID: "r1", Resuming: true}},
		{
			name:       "resume with a carried conversation injects",
			in:         environment.Context{RunnerID: "r1", Resuming: true, Conversation: "history"},
			wantInject: true,
			want:       "history",
		},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			tc.in.Record = record.Record{ID: "t1", SpaceID: "sp"}
			tc.in.WorkDir = t.TempDir()
			tctx, inject := render.NewRender(cfg, render.FakeTokens{}, render.FakePaths{}, render.FakeHookURL{}, render.FakePromptTexts{}).Render(tc.in)
			require.Equal(t, tc.wantInject, inject)
			require.Equal(t, tc.want, tctx.Context)
			require.Equal(t, "run-r1", tctx.RunnerToken)
			require.Equal(t, tc.wantRelay, tctx.RelayToken)
			require.Equal(t, "t1", tctx.ChatID)
		})
	}
}
