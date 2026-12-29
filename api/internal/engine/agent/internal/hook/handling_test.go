package hook_test

import (
	"context"
	"errors"
	"testing"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/canonical"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/hook"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/transcript/deadletter"
	hookport "github.com/char2cs/crowbar/api/internal/engine/agent/port/hook"
)

type ingestCall struct {
	runnerID string
	provider string
	event    string
	raw      []byte
	channel  model.Channel
}

type fakeIngest struct {
	calls []ingestCall
	reply deadletter.IngestReply
	err   error
}

func (f *fakeIngest) Hook(
	_ context.Context,
	runnerID string,
	provider string,
	event string,
	raw []byte,
	channel model.Channel,
) (
	deadletter.IngestReply,
	error,
) {
	f.calls = append(f.calls, ingestCall{runnerID, provider, event, raw, channel})
	return f.reply, f.err
}

type givenAnswer string

func (a givenAnswer) Await(
	context.Context,
) (
	[]byte,
	error,
) {
	return []byte(a), nil
}

func TestHandlerHandle(t *testing.T) {
	cases := []struct {
		name    string
		reply   deadletter.IngestReply
		err     error
		channel model.Channel
	}{
		{name: "reply body", reply: deadletter.IngestReply{Body: []byte(`{"ok":true}`)}, channel: model.ChannelHooks},
		{name: "reply ask", reply: deadletter.IngestReply{Held: givenAnswer("ask-1")}, channel: model.ChannelAPI},
		{name: "empty reply", channel: model.ChannelHooks},
		{name: "not recorded", err: hookport.ErrNotRecorded, channel: model.ChannelHooks},
		{name: "other failure", err: errors.New("boom"), channel: model.ChannelHooks},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			ingest := &fakeIngest{reply: tc.reply, err: tc.err}
			raw := []byte(`{"a":1}`)

			got, err := hook.NewHandler(ingest).Handle(context.Background(), "seg", "claude", canonical.HookToolPre, raw, tc.channel)

			require.Equal(t, []ingestCall{{"seg", "claude", canonical.HookToolPre, raw, tc.channel}}, ingest.calls)
			require.ErrorIs(t, err, tc.err)
			require.Equal(t, tc.reply.Body, got.Body)
			require.Equal(t, tc.reply.Held, got.Held)
		})
	}
}
