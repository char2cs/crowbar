package hook_test

import (
	"context"
	"errors"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/app/access/hook"
	"github.com/char2cs/crowbar/api/internal/engine/agent"
)

var errRefused = errors.New("refused")

type hookCall struct {
	runnerID string
	provider string
	event    string
	raw      []byte
	channel  agent.Channel
}

type fakeRunners struct {
	verifyErr error
	hookErr   error
	reply     agent.HookReply
	verified  []string
	hooks     []hookCall
}

func (f *fakeRunners) Verify(
	_ context.Context,
	token string,
	server string,
) (
	agent.Caller,
	error,
) {
	f.verified = append(f.verified, token+"@"+server)
	return agent.Caller{}, f.verifyErr
}

func (f *fakeRunners) Hook(
	_ context.Context,
	runnerID string,
	provider string,
	event string,
	raw []byte,
	channel agent.Channel,
) (
	agent.HookReply,
	error,
) {
	f.hooks = append(f.hooks, hookCall{runnerID, provider, event, raw, channel})
	return f.reply, f.hookErr
}

func TestHandle(t *testing.T) {
	req := hook.Request{
		Token:    "tok",
		Server:   "crw",
		RunnerID: "r1",
		Provider: "claude",
		Event:    "Stop",
		Body:     []byte("{}"),
	}
	forwarded := []hookCall{{"r1", "claude", "Stop", []byte("{}"), agent.ChannelHooks}}
	tests := []struct {
		name      string
		runners   *fakeRunners
		wantErr   error
		wantHooks []hookCall
		wantReply agent.HookReply
	}{
		{
			name:      "verified token forwards the event",
			runners:   &fakeRunners{reply: agent.HookReply{Body: []byte("ok")}},
			wantHooks: forwarded,
			wantReply: agent.HookReply{Body: []byte("ok")},
		},
		{
			name:    "refused token never reaches the engine",
			runners: &fakeRunners{verifyErr: errRefused},
			wantErr: errRefused,
		},
		{
			name:      "engine error is returned",
			runners:   &fakeRunners{hookErr: errRefused},
			wantErr:   errRefused,
			wantHooks: forwarded,
		},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			reply, err := hook.New(tc.runners).Handle(t.Context(), req)

			require.ErrorIs(t, err, tc.wantErr)
			assert.Equal(t, []string{"tok@crw"}, tc.runners.verified)
			assert.Equal(t, tc.wantHooks, tc.runners.hooks)
			assert.Equal(t, tc.wantReply, reply)
		})
	}
}
