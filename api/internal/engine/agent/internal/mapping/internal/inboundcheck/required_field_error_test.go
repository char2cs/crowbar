package inboundcheck_test

import (
	"testing"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/mapping/internal/inboundcheck"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/engine/agent/descriptor"
)

func TestParse_RequiredFieldMissingIsAHardError(t *testing.T) {
	d := &descriptor.Descriptor{ID: "probe", Events: map[string]descriptor.EventSpec{
		descriptor.HookUserPrompt: {
			Required: []string{"session_id", "message"},
			In:       descriptor.WireRef{descriptor.HookUserPrompt},
			Map:      descriptor.FieldMap{"session_id": descriptor.Paths("session_id"), "message": descriptor.Paths("prompt")},
		},
	}}
	d.Runtime.Hooks.Format = "json"

	_, err := parse(d, descriptor.HookUserPrompt, []byte(`{"prompt":"hi"}`))

	require.Error(t, err)
	var missing *inboundcheck.RequiredFieldError
	require.ErrorAs(t, err, &missing)
	assert.Equal(t, "probe", missing.Descriptor)
	assert.Equal(t, descriptor.HookUserPrompt, missing.Event)
	assert.Equal(t, "session_id", missing.Field, "must name the SPECIFIC missing field")
}

func TestParse_RequiredFieldPresentButEmptyIsStillAHardError(t *testing.T) {
	d := &descriptor.Descriptor{ID: "probe", Events: map[string]descriptor.EventSpec{
		descriptor.HookUserPrompt: {
			Required: []string{"session_id"},
			In:       descriptor.WireRef{descriptor.HookUserPrompt},
			Map:      descriptor.FieldMap{"session_id": descriptor.Paths("session_id")},
		},
	}}
	d.Runtime.Hooks.Format = "json"

	_, err := parse(d, descriptor.HookUserPrompt, []byte(`{"session_id":""}`))

	require.Error(t, err)
	var missing *inboundcheck.RequiredFieldError
	require.ErrorAs(t, err, &missing)
	assert.Equal(t, "session_id", missing.Field)
}

func TestParse_EveryRequiredFieldPresentSucceeds(t *testing.T) {
	d := &descriptor.Descriptor{ID: "probe", Events: map[string]descriptor.EventSpec{
		descriptor.HookUserPrompt: {
			Required: []string{"session_id", "message"},
			In:       descriptor.WireRef{descriptor.HookUserPrompt},
			Map:      descriptor.FieldMap{"session_id": descriptor.Paths("session_id"), "message": descriptor.Paths("prompt")},
		},
	}}
	d.Runtime.Hooks.Format = "json"

	ev, err := parse(d, descriptor.HookUserPrompt, []byte(`{"session_id":"s1","prompt":"hi"}`))

	require.NoError(t, err)
	assert.Equal(t, "s1", ev.SessionID)
	assert.Equal(t, "hi", ev.Message)
}

func TestParse_NoRequiredListMeansNoCheck(t *testing.T) {
	d := probeDescriptor(map[string]map[string]string{descriptor.HookUserPrompt: {"message": "prompt"}})

	_, err := parse(d, descriptor.HookUserPrompt, []byte(`{}`))

	assert.NoError(t, err)
}

func TestParse_ARefusalNamesTheDescriptorEventAndFieldInItsMessage(t *testing.T) {
	d := &descriptor.Descriptor{ID: "probe", Events: map[string]descriptor.EventSpec{
		descriptor.HookUserPrompt: {
			Required: []string{"session_id"}, In: descriptor.WireRef{descriptor.HookUserPrompt},
			Map: descriptor.FieldMap{"session_id": descriptor.Paths("session_id")},
		},
	}}
	d.Runtime.Hooks.Format = "json"
	d.Runtime.Hooks.RequirePayloadFields = []string{"session_id"}

	_, missing := parse(d, descriptor.HookUserPrompt, []byte(`{"prompt":"hi"}`))
	_, foreign := parse(d, descriptor.HookUserPrompt, []byte(`{"session_id":""}`))
	_, mismatch := parse(idleVariantDescriptor(), descriptor.HookIdle, []byte(`{"session_id":"s1","message":"other"}`))

	require.ErrorContains(t, missing, `descriptor "probe" event "user_prompt"`)
	require.ErrorContains(t, missing, `field "session_id"`)
	require.ErrorContains(t, foreign, `missing "session_id"`)
	require.ErrorContains(t, mismatch, `event "idle"`)
}

func idleVariantDescriptor() (d *descriptor.Descriptor) {
	d = &descriptor.Descriptor{ID: "probe", Events: map[string]descriptor.EventSpec{
		descriptor.HookIdle: {
			In:   descriptor.WireRef{"Notification"},
			When: descriptor.WhenMap{"message": {"waiting for input"}},
			Map:  descriptor.FieldMap{"session_id": descriptor.Paths("session_id")},
		},
		descriptor.HookNotification: {
			In:  descriptor.WireRef{"Notification"},
			Map: descriptor.FieldMap{"session_id": descriptor.Paths("session_id"), "message": descriptor.Paths("message")},
		},
	}}
	d.Runtime.Hooks.Format = "json"
	return d
}
