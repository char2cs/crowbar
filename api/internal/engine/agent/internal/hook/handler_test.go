package hook_test

import (
	"context"
	"errors"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/hook"
	modelhook "github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/hook"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/session"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/transcript"
	"github.com/char2cs/crowbar/api/internal/engine/agent/port"
)

type ingestCall struct {
	runnerID string
	provider string
	event    string
	raw      []byte
	channel  session.Channel
}

type fakeIngest struct {
	calls []ingestCall
	reply transcript.IngestReply
	err   error
}

func (f *fakeIngest) Hook(
	_ context.Context,
	runnerID string,
	provider string,
	event string,
	raw []byte,
	channel session.Channel,
) (
	transcript.IngestReply,
	error,
) {
	f.calls = append(f.calls, ingestCall{runnerID, provider, event, raw, channel})
	return f.reply, f.err
}

func TestHandlerHandle(t *testing.T) {
	cases := []struct {
		name    string
		reply   transcript.IngestReply
		err     error
		channel session.Channel
	}{
		{name: "reply body", reply: transcript.IngestReply{Body: []byte(`{"ok":true}`)}, channel: session.ChannelHooks},
		{name: "reply ask", reply: transcript.IngestReply{Ask: "ask-1"}, channel: session.ChannelAPI},
		{name: "empty reply", channel: session.ChannelHooks},
		{name: "not recorded", err: port.ErrHookNotRecorded, channel: session.ChannelHooks},
		{name: "other failure", err: errors.New("boom"), channel: session.ChannelHooks},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			ingest := &fakeIngest{reply: tc.reply, err: tc.err}
			raw := []byte(`{"a":1}`)

			got, err := hook.NewHandler(ingest).Handle(context.Background(), "seg", "claude", modelhook.ToolPre, raw, tc.channel)

			require.Equal(t, []ingestCall{{"seg", "claude", modelhook.ToolPre, raw, tc.channel}}, ingest.calls)
			require.ErrorIs(t, err, tc.err)
			require.Equal(t, tc.reply.Body, got.Body)
			require.Equal(t, tc.reply.Ask, got.Ask)
		})
	}
}
