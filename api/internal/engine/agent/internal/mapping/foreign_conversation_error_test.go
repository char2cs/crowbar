package mapping_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/engine/agent/descriptor"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/mapping"
)

func TestParse_DropsAPayloadThatIsNotThisCLIsOwnConversation(t *testing.T) {
	d := probeDescriptor(
		map[string]map[string]string{descriptor.HookUserPrompt: {"message": "prompt"}},
		"transcript_path",
	)

	_, err := parse(d, descriptor.HookUserPrompt,
		[]byte(`{"prompt":"consolidate memories","transcript_path":null}`))

	require.ErrorIs(t, err, mapping.ErrForeignConversation)
	var foreign *mapping.ForeignConversationError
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

	require.ErrorIs(t, nullErr, mapping.ErrForeignConversation)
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

	require.ErrorIs(t, err, mapping.ErrForeignConversation,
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
