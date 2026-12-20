package hookdoc_test

import (
	"testing"

	modelcanonical "github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/canonical"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/mapping/internal/inboundcore"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/engine/agent/descriptor"
)

func TestParse_ADeltaIsSequencedOnlyWhenTheDescriptorMapsAnIndex(t *testing.T) {
	plain := probeDescriptor(map[string]map[string]string{descriptor.HookMessageDelta: {"text": "t", "message_id": "m"}})
	indexed := probeDescriptor(map[string]map[string]string{
		descriptor.HookMessageDelta: {"text": "t", "index": "i", "final": "done"},
	})

	a, err := parse(plain, descriptor.HookMessageDelta, []byte(`{"t":"he","m":"m1"}`))
	require.NoError(t, err)
	b, err := parse(indexed, descriptor.HookMessageDelta, []byte(`{"t":"llo","i":3,"done":true}`))
	require.NoError(t, err)

	assert.False(t, a.Delta.Sequenced)
	assert.Equal(t, "m1", a.Delta.MessageID)
	assert.True(t, b.Delta.Sequenced)
	assert.Equal(t, 3, b.Delta.Index)
	assert.True(t, b.Delta.Final)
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
