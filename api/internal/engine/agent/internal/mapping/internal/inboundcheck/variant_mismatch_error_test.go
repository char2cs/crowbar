package inboundcheck_test

import (
	"testing"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/mapping/internal/inboundcheck"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/engine/agent/descriptor"
)

func TestParse_HooksChannelAppliesTheWhenDiscriminator(t *testing.T) {
	d := idleVariantDescriptor()

	ev, err := parse(d, descriptor.HookIdle, []byte(`{"session_id":"s1","message":"waiting for input"}`))

	require.NoError(t, err)
	assert.Equal(t, descriptor.HookIdle, ev.Kind)
	assert.Equal(t, "s1", ev.SessionID)
}

func TestParse_HooksChannelRefusesADeliveryItsWhenDoesNotMatch(t *testing.T) {
	d := idleVariantDescriptor()

	_, err := parse(d, descriptor.HookIdle, []byte(`{"session_id":"s1","message":"needs permission"}`))

	require.Error(t, err)
	require.ErrorIs(t, err, inboundcheck.ErrVariantMismatch)
	var mismatch *inboundcheck.VariantMismatchError
	require.ErrorAs(t, err, &mismatch)
	assert.Equal(t, "probe", mismatch.Descriptor)
	assert.Equal(t, descriptor.HookIdle, mismatch.Event)
	assert.Equal(t, string(descriptor.ChannelHooks), mismatch.Channel)
}

func TestParse_ADeliveryWithNoDiscriminatorFieldIsRefused(t *testing.T) {
	d := idleVariantDescriptor()

	_, err := parse(d, descriptor.HookIdle, []byte(`{"session_id":"s1"}`))

	require.ErrorIs(t, err, inboundcheck.ErrVariantMismatch)
}

func TestParse_TheDiscriminatorIsCheckedBeforeRequiredFields(t *testing.T) {
	d := &descriptor.Descriptor{ID: "probe", Events: map[string]descriptor.EventSpec{
		descriptor.HookIdle: {
			Required: []string{"session_id"},
			In:       descriptor.WireRef{"Notification"},
			When:     descriptor.WhenMap{"message": {"waiting for input"}},
			Map:      descriptor.FieldMap{"session_id": descriptor.Paths("session_id")},
		},
	}}
	d.Runtime.Hooks.Format = "json"

	_, err := parse(d, descriptor.HookIdle, []byte(`{"message":"needs permission"}`))

	require.ErrorIs(t, err, inboundcheck.ErrVariantMismatch)
	var missing *inboundcheck.RequiredFieldError
	assert.NotErrorAs(t, err, &missing,
		"a different variant of the same hook is not a missing required field")
}

func TestParse_AChannelScopedEventReadsItsOwnBlocksWhen(t *testing.T) {
	d := &descriptor.Descriptor{ID: "probe", Events: map[string]descriptor.EventSpec{
		descriptor.HookIdle: {
			Hooks: &descriptor.ChannelBlock{
				In:   descriptor.WireRef{"Notification"},
				When: descriptor.WhenMap{"message": {"hooks-idle"}},
				Map:  descriptor.FieldMap{"session_id": descriptor.Paths("session_id")},
			},
			API: &descriptor.ChannelBlock{
				In:   descriptor.WireRef{"status/changed"},
				When: descriptor.WhenMap{"status": {"idle"}},
				Map:  descriptor.FieldMap{"session_id": descriptor.Paths("threadId")},
			},
		},
	}}
	d.Runtime.Hooks.Format = "json"

	_, err := parseOn(d, descriptor.HookIdle,
		[]byte(`{"session_id":"s1","status":"idle"}`), descriptor.ChannelHooks)
	require.ErrorIs(t, err, inboundcheck.ErrVariantMismatch,
		"the api block's own discriminator must not satisfy a hooks delivery")

	ev, err := parseOn(d, descriptor.HookIdle,
		[]byte(`{"session_id":"s1","message":"hooks-idle"}`), descriptor.ChannelHooks)
	require.NoError(t, err)
	assert.Equal(t, "s1", ev.SessionID)
}
