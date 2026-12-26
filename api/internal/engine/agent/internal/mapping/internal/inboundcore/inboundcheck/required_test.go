package inboundcheck_test

import (
	"testing"

	"github.com/char2cs/crowbar/api/internal/engine/agent/descriptor"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/mapping/internal/inboundcore/inboundcheck"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/mapwalk"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/payload"

	"github.com/stretchr/testify/require"
)

func TestCheckRequired(t *testing.T) {
	tests := []struct {
		name    string
		decoded map[string]any
		want    error
	}{
		{name: "present", decoded: map[string]any{"text": "hi"}},
		{name: "absent", decoded: map[string]any{}, want: inboundcheck.ErrRequiredFieldMissing},
		{name: "null delta text", decoded: map[string]any{"text": nil}, want: inboundcheck.ErrVariantMismatch},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			requireOutcome(t, checkDelta(tc.decoded), tc.want)
		})
	}
}

func requireOutcome(
	t *testing.T,
	got error,
	want error,
) {
	t.Helper()
	if want == nil {
		require.NoError(t, got)
		return
	}
	require.ErrorIs(t, got, want)
}

func checkDelta(
	decoded map[string]any,
) error {
	d := &descriptor.Descriptor{ID: "probe", Events: map[string]descriptor.EventSpec{
		descriptor.HookMessageDelta: {
			Required: []string{"text"},
			Map:      descriptor.FieldMap{"text": descriptor.Paths("text")},
		},
	}}
	source := payload.Payload[descriptor.Expr]{
		Canonical: descriptor.HookMessageDelta,
		Fields:    d.Events[descriptor.HookMessageDelta].Map,
		Decoded:   decoded,
		Resolve:   resolveText,
	}
	return inboundcheck.CheckRequired(d, descriptor.HookMessageDelta, descriptor.ChannelHooks, source)
}

func resolveText(
	doc map[string]any,
	expr descriptor.Expr,
) (
	any,
	bool,
) {
	return mapwalk.Walk(doc, expr[0].Source())
}
