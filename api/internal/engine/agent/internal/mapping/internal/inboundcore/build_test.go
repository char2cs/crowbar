package inboundcore_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/engine/agent/descriptor"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model"
)

func TestBuild_EachContentKindCarriesItsOwnPayload(t *testing.T) {
	cases := []struct {
		name    string
		kind    string
		fields  map[string]string
		payload string
		want    any
		got     func(event model.CanonicalEvent) any
	}{
		{
			name:    "message complete",
			kind:    descriptor.HookMessageComplete,
			fields:  map[string]string{"turn_id": "turn", "message_id": "id", "text": "body", "phase": "phase"},
			payload: `{"turn":"t1","id":"m1","body":"done","phase":"final"}`,
			want:    &model.MessageComplete{TurnID: "t1", MessageID: "m1", Text: "done", Phase: "final"},
			got:     func(event model.CanonicalEvent) any { return event.Complete },
		},
		{
			name:    "compaction before",
			kind:    descriptor.HookCompactPre,
			fields:  map[string]string{"trigger": "trigger"},
			payload: `{"trigger":"auto"}`,
			want:    &model.InterruptEvent{Kind: model.InterruptCompaction, Detail: "auto"},
			got:     func(event model.CanonicalEvent) any { return event.Interrupt },
		},
		{
			name:    "compaction after",
			kind:    descriptor.HookCompactPost,
			fields:  map[string]string{"trigger": "trigger"},
			payload: `{"trigger":"auto"}`,
			want:    &model.InterruptEvent{Kind: model.InterruptCompaction, Detail: "auto", Resolved: true},
			got:     func(event model.CanonicalEvent) any { return event.Interrupt },
		},
		{
			name:    "turn failed",
			kind:    descriptor.HookTurnFailed,
			fields:  map[string]string{"reason": "why", "detail": "more", "failure_kind": "code"},
			payload: `{"why":"boom","more":"stack","code":"401"}`,
			want:    &model.TurnFailure{Reason: "boom", Detail: "stack", Kind: descriptor.FailureAuth},
			got:     func(event model.CanonicalEvent) any { return event.Failure },
		},
		{
			name:    "session start maps its reason",
			kind:    descriptor.HookSessionStart,
			fields:  map[string]string{"reason": "source"},
			payload: `{"source":"clear"}`,
			want:    "reset",
			got:     func(event model.CanonicalEvent) any { return event.Reason },
		},
		{
			name:    "notification",
			kind:    descriptor.HookNotification,
			fields:  map[string]string{"message": "text"},
			payload: `{"text":"heads up"}`,
			want:    &model.InterruptEvent{Kind: model.InterruptNotification, Detail: "heads up"},
			got:     func(event model.CanonicalEvent) any { return event.Interrupt },
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			d := probeDescriptor(map[string]map[string]string{tc.kind: tc.fields})
			event := d.Events[tc.kind]
			event.StatusMap = map[string]string{"401": descriptor.FailureAuth, "clear": "reset"}
			d.Events[tc.kind] = event

			got, err := parse(d, tc.kind, []byte(tc.payload))

			require.NoError(t, err)
			assert.Equal(t, tc.want, tc.got(got))
		})
	}
}
