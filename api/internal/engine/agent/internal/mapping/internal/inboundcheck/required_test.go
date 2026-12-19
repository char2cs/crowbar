package inboundcheck_test

import (
	"testing"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/mapping/internal/inboundcheck"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/engine/agent/descriptor"
)

func requiring(canonical string) *descriptor.Descriptor {
	d := probeDescriptor(map[string]map[string]string{canonical: {"session_id": "session_id", "text": "payload.text"}})
	ev := d.Events[canonical]
	ev.Required = []string{"session_id", "text"}
	d.Events[canonical] = ev
	return d
}

func TestParse_ADeltaWithNullTextIsDroppedQuietly(t *testing.T) {
	for _, kind := range []string{descriptor.HookMessageDelta, descriptor.HookReasoningDelta, descriptor.HookToolOutputDelta} {
		_, err := parse(requiring(kind), kind, []byte(`{"session_id":"s1","payload":{"text":null}}`))

		require.ErrorIs(t, err, inboundcheck.ErrVariantMismatch, kind)
		assert.NotErrorIs(t, err, inboundcheck.ErrRequiredFieldMissing, kind)
	}
}

func TestParse_OnlyANullDeltaTextIsExcused(t *testing.T) {
	cases := map[string]struct{ kind, payload string }{
		"absent text on a delta":        {descriptor.HookMessageDelta, `{"session_id":"s1","payload":{}}`},
		"null session on a delta":       {descriptor.HookMessageDelta, `{"session_id":null,"payload":{"text":"x"}}`},
		"null text on a non-delta kind": {descriptor.HookTurnStop, `{"session_id":"s1","payload":{"text":null}}`},
	}
	for name, c := range cases {
		_, err := parse(requiring(c.kind), c.kind, []byte(c.payload))

		require.ErrorIs(t, err, inboundcheck.ErrRequiredFieldMissing, name)
	}
}
