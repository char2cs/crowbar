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
	awaitErr  error
	reply     agent.HookReply
	held      map[string][]byte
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

func (f *fakeRunners) Holds(
	askID string,
) bool {
	_, held := f.held[askID]
	return held
}

func (f *fakeRunners) Await(
	_ context.Context,
	askID string,
) (
	[]byte,
	error,
) {
	return f.held[askID], f.awaitErr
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
			runners:   &fakeRunners{reply: agent.HookReply{Body: []byte("ok"), Ask: "ask-1"}},
			wantHooks: forwarded,
			wantReply: hookview.ReplyView{Body: []byte("ok"), AskID: "ask-1"},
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
			reply, err := hook.New(tc.runners, tc.runners).Handle(t.Context(), req)

			require.ErrorIs(t, err, tc.wantErr)
			assert.Equal(t, []string{"tok@r1"}, tc.runners.verified)
			assert.Equal(t, tc.wantHooks, tc.runners.hooks)
			assert.Equal(t, tc.wantReply, reply)
		})
	}
}

func TestAnswers(t *testing.T) {
	tests := []struct {
		name      string
		runners   *fakeRunners
		wantHeld  bool
		wantErr   error
		wantReply hookview.AnswerView
	}{
		{
			name:      "held ask yields its answer",
			runners:   &fakeRunners{held: map[string][]byte{"ask-1": []byte("yes")}},
			wantHeld:  true,
			wantReply: hookview.AnswerView{Stdout: []byte("yes")},
		},
		{
			name:     "await failure is returned",
			runners:  &fakeRunners{held: map[string][]byte{"ask-1": nil}, awaitErr: errRefused},
			wantHeld: true,
			wantErr:  errRefused,
		},
		{
			name:    "unheld ask",
			runners: &fakeRunners{},
		},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			access := hook.New(tc.runners, tc.runners)

			answer, err := access.Await(t.Context(), "ask-1")

			assert.Equal(t, tc.wantHeld, access.Holds("ask-1"))
			require.ErrorIs(t, err, tc.wantErr)
			assert.Equal(t, tc.wantReply, answer)
		})
	}
}
