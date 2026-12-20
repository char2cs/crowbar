package inboundcheck_test

import (
	"testing"

	modelcanonical "github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/canonical"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/mapping/internal/inboundcheck"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/mapping/internal/inboundcore"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/engine/agent/descriptor"
)

func TestParse_DropsAPayloadThatIsNotThisCLIsOwnConversation(t *testing.T) {
	d := probeDescriptor(
		map[string]map[string]string{descriptor.HookUserPrompt: {"message": "prompt"}},
		"transcript_path",
	)

	_, err := parse(d, descriptor.HookUserPrompt,
		[]byte(`{"prompt":"consolidate memories","transcript_path":null}`))

	require.ErrorIs(t, err, inboundcheck.ErrForeignConversation)
	var foreign *inboundcheck.ForeignConversationError
	require.ErrorAs(t, err, &foreign)
	assert.Equal(t, "transcript_path", foreign.Field,
		"the drop must say which declared field gave it away")
}

func TestParse_TreatsAnExplicitNullAsAbsentForTheOwnershipGuard(t *testing.T) {
	d := probeDescriptor(
		map[string]map[string]string{descriptor.HookUserPrompt: {"message": "prompt"}},
		"transcript_path",
	)

	_, nullErr := parse(d, descriptor.HookUserPrompt, []byte(`{"transcript_path":null}`))
	_, realErr := parse(d, descriptor.HookUserPrompt,
		[]byte(`{"prompt":"hi","transcript_path":"/rollouts/x.jsonl"}`))

	require.ErrorIs(t, nullErr, inboundcheck.ErrForeignConversation)
	assert.NoError(t, realErr)
}

func TestParse_ADescriptorDeclaringNoGuardIsUnaffected(t *testing.T) {
	d := probeDescriptor(map[string]map[string]string{descriptor.HookUserPrompt: {"message": "prompt"}})

	_, err := parse(d, descriptor.HookUserPrompt, []byte(`{"prompt":"hi","transcript_path":null}`))

	assert.NoError(t, err)
}

func TestRegression_ADualShapeEventStillCatchesAForeignHooksPayload(t *testing.T) {
	d := probeDescriptor(
		map[string]map[string]string{descriptor.HookUserPrompt: {"message": "prompt"}},
		"transcript_path",
	)
	d.Runtime.Transport = "api"

	_, err := parse(d, descriptor.HookUserPrompt,
		[]byte(`{"prompt":"MEMORY-WRITING-AGENT-PHASE-2-CONSOLIDATION","transcript_path":null}`))

	require.ErrorIs(t, err, inboundcheck.ErrForeignConversation,
		"a hooks-shaped delivery of a dual-shape event must still be checked, even though the "+
			"EVENT's declared transport is api")
}

func TestParse_ADualShapeEventStillAcceptsAGenuineAPIPayload(t *testing.T) {
	d := probeDescriptor(
		map[string]map[string]string{descriptor.HookUserPrompt: {"message": "prompt"}},
		"transcript_path",
	)
	d.Runtime.Transport = "api"

	_, err := parse(d, descriptor.HookUserPrompt, []byte(`{"prompt":"hi"}`))

	assert.NoError(t, err, "an api-transport payload never carries transcript_path; its absence is not foreign")
}

func probeDescriptor(
	events map[string]map[string]string,
	require_ ...string,
) (d *descriptor.Descriptor) {
	d = &descriptor.Descriptor{ID: "probe", Events: map[string]descriptor.EventSpec{}}
	d.Runtime.Hooks.Format = "json"
	d.Runtime.Hooks.RequirePayloadFields = require_
	for canonical, fields := range events {
		d.Events[canonical] = descriptor.EventSpec{In: descriptor.WireRef{canonical}, Map: fieldMap(fields)}
	}
	return d
}

func parse(
	d *descriptor.Descriptor,
	canonical string,
	raw []byte,
) (
	modelcanonical.Event,
	error,
) {
	return parseOn(d, canonical, raw, descriptor.ChannelHooks)
}

func fieldMap(fields map[string]string) (out descriptor.FieldMap) {
	out = make(descriptor.FieldMap, len(fields))
	for k, v := range fields {
		out[k] = descriptor.Paths(v)
	}
	return out
}

func parseOn(
	d *descriptor.Descriptor,
	canonical string,
	raw []byte,
	channel descriptor.Channel,
) (
	modelcanonical.Event,
	error,
) {
	return inboundcore.NewCore(d, noOrigin{}).Parse(canonical, raw, channel)
}

type noOrigin struct{}

func (noOrigin) MatchInjectedPrompt(string) (
	descriptor.InjectedPromptSpec,
	bool,
) {
	return descriptor.InjectedPromptSpec{}, false
}
