package inboundcore_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/engine/agent/descriptor"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/mapping/internal/inboundcore"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/mapping/internal/inboundcore/inboundcheck"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/canonical"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/canonical/plan"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/canonical/subagent"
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

func TestParse_MapsDescriptorDeclaredTurnStatus(t *testing.T) {
	d := &descriptor.Descriptor{ID: "probe", Events: map[string]descriptor.EventSpec{
		descriptor.HookTurnStop: {
			In: descriptor.WireRef{"turn/completed"},
			Map: descriptor.FieldMap{
				"turn_id":     descriptor.Paths("turn.id"),
				"turn_status": descriptor.Paths("turn.status"),
			},
			StatusMap: map[string]string{"completed": "completed", "cancelled": "interrupted"},
		},
	}}
	d.Runtime.Hooks.Format = "json"

	ev, err := parse(d, descriptor.HookTurnStop, []byte(`{"turn":{"id":"t1","status":"cancelled"}}`))

	require.NoError(t, err)
	assert.Equal(t, "t1", ev.TurnID)
	assert.Equal(t, "interrupted", ev.TurnStatus)
}

func TestParse_APlanUpdateReadsTheWholeListSkippingTextlessRows(t *testing.T) {
	d := &descriptor.Descriptor{ID: "probe", Events: map[string]descriptor.EventSpec{
		descriptor.HookPlanUpdate: {
			In: descriptor.WireRef{"plan"},
			Steps: &descriptor.StepsSpec{
				Items: "plan", Text: "step", Status: "status", StatusMap: map[string]string{"done": "completed"},
			},
		},
	}}
	d.Runtime.Hooks.Format = "json"

	ev, err := parse(d, descriptor.HookPlanUpdate, []byte(
		`{"plan":[{"step":"a","status":"done"},{"step":"","status":"x"},{"step":"b","status":"weird"}]}`,
	))
	require.NoError(t, err)
	none, err := parse(d, descriptor.HookPlanUpdate, []byte(`{"plan":[{"step":""}]}`))
	require.NoError(t, err)

	assert.Equal(t, []plan.Step{{Text: "a", Status: "completed"}, {Text: "b", Status: "weird"}}, ev.Plan)
	assert.Nil(t, none.Plan)
}

func TestParse_BuildsAPlanStepWithItsStatusInCrowbarsWords(t *testing.T) {
	d := &descriptor.Descriptor{ID: "probe", Events: map[string]descriptor.EventSpec{
		descriptor.HookPlanStep: {
			In: descriptor.WireRef{"step"}, StatusMap: map[string]string{"running": "in_progress"},
			Map: fieldMap(map[string]string{
				"scope_id": "scope", "step_id": "id", "text": "title", "detail": "note", "status": "state",
			}),
		},
	}}
	d.Runtime.Hooks.Format = "json"

	ev, err := parse(d, descriptor.HookPlanStep, []byte(`{"scope":"sub-1","id":"2","title":"Write","note":"n","state":"running"}`))

	require.NoError(t, err)
	require.NotNil(t, ev.Step)
	assert.Equal(t, "2", ev.Step.StepID)
	assert.Equal(t, "Write", ev.Step.Text)
	assert.Equal(t, "n", ev.Step.Detail)
	assert.Equal(t, "in_progress", ev.Step.Status)
	require.NotNil(t, ev.Subagent)
	assert.Equal(t, "sub-1", ev.Subagent.ID, "a step run under a scope belongs to that subagent")
}

func TestParse_BuildsSubagentAndInterruptEvents(t *testing.T) {
	d := probeDescriptor(map[string]map[string]string{
		descriptor.HookSubagentPre:  {"scope_id": "agent_id", "agent_type": "agent_type"},
		descriptor.HookSubagentPost: {"scope_id": "agent_id", "result": "last", "status": "state", "usage.tokens": "used.tokens"},
		descriptor.HookNotification: {"message": "message"},
		descriptor.HookPermission:   {"message": "tool_name"},
		descriptor.HookCompactPre:   {"trigger": "trigger"},
		descriptor.HookCompactPost:  {"trigger": "trigger"},
	})

	sub, err := parse(d, descriptor.HookSubagentPre, []byte(`{"agent_id":"a1","agent_type":"explore"}`))
	require.NoError(t, err)
	require.NotNil(t, sub.Subagent)
	assert.Equal(t, "a1", sub.Subagent.ID)
	assert.Equal(t, "explore", sub.Subagent.AgentType)
	assert.Nil(t, sub.Subagent.Usage, "nothing spent is reported")

	stop, err := parse(d, descriptor.HookSubagentPost, []byte(`{"agent_id":"a1","last":"done it","state":"x","used":{"tokens":12}}`))
	require.NoError(t, err)
	assert.Equal(t, subagent.Event{ID: "a1", Result: "done it", Status: "x", Usage: &subagent.Usage{Tokens: 12}},
		*stop.Subagent)

	note, err := parse(d, descriptor.HookNotification, []byte(`{"message":"waiting on you"}`))
	require.NoError(t, err)
	require.NotNil(t, note.Interrupt)
	assert.Equal(t, canonical.InterruptNotification, note.Interrupt.Kind)
	assert.Equal(t, "waiting on you", note.Interrupt.Detail)
	assert.False(t, note.Interrupt.Resolved)

	perm, err := parse(d, descriptor.HookPermission, []byte(`{"tool_name":"Bash"}`))
	require.NoError(t, err)
	require.NotNil(t, perm.Interrupt)
	assert.Equal(t, canonical.InterruptPermission, perm.Interrupt.Kind)

	pre, err := parse(d, descriptor.HookCompactPre, []byte(`{"trigger":"auto"}`))
	require.NoError(t, err)
	require.NotNil(t, pre.Interrupt)
	assert.Equal(t, canonical.InterruptCompaction, pre.Interrupt.Kind)
	assert.False(t, pre.Interrupt.Resolved)

	post, err := parse(d, descriptor.HookCompactPost, []byte(`{"trigger":"auto"}`))
	require.NoError(t, err)
	require.NotNil(t, post.Interrupt)
	assert.True(t, post.Interrupt.Resolved, "a completed compaction is a resolved interruption")
}

func TestParse_TellsAReportOfNothingRunningFromNoReport(t *testing.T) {
	d := probeDescriptor(map[string]map[string]string{descriptor.HookTurnStop: {"session_id": "sid"}})
	event := d.Events[descriptor.HookTurnStop]
	event.RunningTasks = &descriptor.RunningTasksSpec{Items: "tasks", ID: "id"}
	d.Events[descriptor.HookTurnStop] = event

	for payload, want := range map[string]*subagent.TaskReport{
		`{"tasks":[{"id":"a"},{"kind":"nameless"},{"id":"b"}]}`: {Running: []string{"a", "b"}},
		`{"tasks":[]}`: {Running: []string{}},
		`{}`:           nil,
	} {
		ev, err := parse(d, descriptor.HookTurnStop, []byte(payload))

		require.NoError(t, err)
		assert.Equal(t, want, ev.Tasks, payload)
	}
}

func TestParse_AnUndeclaredNewKindNeverFires(t *testing.T) {
	testCases := []struct {
		name      string
		canonical string
	}{
		{name: "elicitation", canonical: descriptor.HookElicitation},
		{name: "tool failure", canonical: descriptor.HookToolFail},
	}

	d := probeDescriptor(map[string]map[string]string{
		descriptor.HookPermission: {"session_id": "session_id", "message": "tool_name"},
	})

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			_, err := parse(d, tc.canonical, []byte(`{"message":"anything"}`))

			assert.ErrorIs(t, err, inboundcore.ErrUndeclaredEvent,
				"an unmapped kind must degrade to never being reported")
		})
	}
}

func TestRegression_AskChannelSelectionDoesNotReadTheOtherShapesFields(t *testing.T) {
	d := permissionChannelSplitDescriptor()

	apiPayload := []byte(`{"threadId":"api-session","reason":"api reason","tool":"api-tool"}`)
	_, err := parseOn(d, descriptor.HookPermission, apiPayload, descriptor.ChannelHooks)
	var missing *inboundcheck.RequiredFieldError
	require.ErrorAs(t, err, &missing,
		"the hooks block's session_id: path does not exist in an api-shaped payload")
	assert.Equal(t, "session_id", missing.Field)

	hooksPayload := []byte(
		`{"session_id":"hooks-session","message":"hooks message","tool_name":"hooks-tool"}`,
	)
	_, err = parseOn(d, descriptor.HookPermission, hooksPayload, descriptor.ChannelAPI)
	require.ErrorAs(t, err, &missing,
		"the api block's threadId: path does not exist in a hooks-shaped payload")
	assert.Equal(t, "session_id", missing.Field)
}

func permissionChannelSplitDescriptor() (d *descriptor.Descriptor) {
	d = &descriptor.Descriptor{ID: "probe", Events: map[string]descriptor.EventSpec{
		descriptor.HookPermission: {
			Required: []string{"session_id", "tool_name"},
			API: &descriptor.ChannelBlock{
				Ask: descriptor.WireRef{"approval/request"},
				Map: descriptor.FieldMap{
					"session_id": descriptor.Paths("threadId"), "message": descriptor.Paths("reason"), "tool_name": descriptor.Paths("tool"),
				},
			},
			Hooks: &descriptor.ChannelBlock{
				Ask: descriptor.WireRef{"PermissionRequest"},
				Map: descriptor.FieldMap{
					"session_id": descriptor.Paths("session_id"), "message": descriptor.Paths("message"), "tool_name": descriptor.Paths("tool_name"),
				},
			},
			Reply: map[string]string{"allow": `{"decision":"accept"}`},
		},
	}}
	d.Runtime.Hooks.Format = "json"
	return d
}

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

func requiring(kind string) *descriptor.Descriptor {
	d := probeDescriptor(map[string]map[string]string{kind: {"session_id": "session_id", "text": "payload.text"}})
	ev := d.Events[kind]
	ev.Required = []string{"session_id", "text"}
	d.Events[kind] = ev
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
