package hook_test

import (
	"context"
	"errors"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/app/access/hook"
	"github.com/char2cs/crowbar/api/internal/app/model/hookview"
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

func (f *fakeRunners) VerifyHook(
	token string,
	runnerID string,
) error {
	f.verified = append(f.verified, token+"@"+runnerID)
	return f.verifyErr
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

type givenAnswer struct {
	stdout []byte
	err    error
}

func (a givenAnswer) Await(
	context.Context,
) (
	[]byte,
	error,
) {
	return a.stdout, a.err
}

func TestHandle(t *testing.T) {
	req := hookview.Request{
		Token:    "tok",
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
		wantReply hookview.ReplyView
	}{
		{
			name:      "verified token forwards the event",
			runners:   &fakeRunners{reply: agent.HookReply{Body: []byte("ok"), Held: givenAnswer{stdout: []byte("yes")}}},
			wantHooks: forwarded,
			wantReply: hookview.ReplyView{Body: []byte("ok"), Held: givenAnswer{stdout: []byte("yes")}},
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
			assert.Equal(t, []string{"tok@r1"}, tc.runners.verified)
			assert.Equal(t, tc.wantHooks, tc.runners.hooks)
			assert.Equal(t, tc.wantReply, reply)
		})
	}
}
