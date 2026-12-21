package inboundcore_test

import (
	"strings"
	"testing"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/mapwalk"

	modelcanonical "github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/canonical"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/mapping/internal/inboundcore"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/mapping/internal/inboundcore/inboundcheck"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/engine/agent/descriptor"
)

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

func fieldMap(fields map[string]string) (out descriptor.FieldMap) {
	out = make(descriptor.FieldMap, len(fields))
	for k, v := range fields {
		out[k] = descriptor.Paths(v)
	}
	return out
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

func channelSplitDescriptor() (d *descriptor.Descriptor) {
	d = &descriptor.Descriptor{ID: "probe", Events: map[string]descriptor.EventSpec{
		descriptor.HookToolPre: {
			Required: []string{"session_id", "tool_id", "tool_name"},
			API: &descriptor.ChannelBlock{
				In:   descriptor.WireRef{"item/started"},
				When: descriptor.WhenMap{"item.type": {"commandExecution", "fileChange"}},
				Map: descriptor.FieldMap{
					"session_id": descriptor.Paths("threadId"), "tool_id": descriptor.Paths("item.id"), "tool_name": descriptor.Paths("item.type"),
				},
			},
			Hooks: &descriptor.ChannelBlock{
				In: descriptor.WireRef{"PreToolUse"},
				Map: descriptor.FieldMap{
					"session_id": descriptor.Paths("session_id"), "tool_id": descriptor.Paths("tool_use_id"), "tool_name": descriptor.Paths("tool_name"),
				},
			},
		},
	}}
	d.Runtime.Hooks.Format = "json"
	return d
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

func TestParse_AnOversizedSchemaIsDroppedNotTruncated(t *testing.T) {
	d := probeDescriptor(map[string]map[string]string{
		descriptor.HookElicitation: {"message": "message", "schema": "requested_schema"},
	})
	raw := []byte(`{"message":"pick","requested_schema":{"blob":"` +
		strings.Repeat("x", 9<<10) + `"}}`)

	ev, err := parse(d, descriptor.HookElicitation, raw)

	require.NoError(t, err)
	require.NotNil(t, ev.Choice)
	assert.Nil(t, ev.Choice.Schema)
	assert.Equal(t, "pick", ev.Choice.Question, "the question survives the schema being dropped")
}

func TestParse_MapsTheConversationFields(t *testing.T) {
	d := probeDescriptor(map[string]map[string]string{
		descriptor.HookUserPrompt: {"message": "prompt", "session_id": "session_id"},
	})

	ev, err := parse(d, descriptor.HookUserPrompt, []byte(`{"prompt":"hi","session_id":"s1"}`))

	require.NoError(t, err)
	assert.Equal(t, descriptor.HookUserPrompt, ev.Kind)
	assert.Equal(t, "hi", ev.Message)
	assert.Equal(t, "s1", ev.SessionID)
}

func TestParse_UnmappedFieldsStayZero(t *testing.T) {
	d := probeDescriptor(map[string]map[string]string{descriptor.HookTurnStop: {"message": "last"}})

	ev, err := parse(d, descriptor.HookTurnStop, []byte(`{"last":"done","effort":{"level":"high"}}`))

	require.NoError(t, err)
	assert.Equal(t, "done", ev.Message)
	assert.Empty(t, ev.Effort, "a field the descriptor does not map must not be guessed at")
}

func TestParse_AnUndeclaredEventIsReportedAsUndeclared(t *testing.T) {
	d := probeDescriptor(map[string]map[string]string{descriptor.HookTurnStop: {"message": "last"}})

	_, err := parse(d, descriptor.HookNotification, []byte(`{}`))

	assert.ErrorIs(t, err, inboundcore.ErrUndeclaredEvent)
}

func TestParse_ToolEventCarriesTheMappedEditBeforeAndAfterText(t *testing.T) {
	d := probeDescriptor(map[string]map[string]string{
		descriptor.HookToolPre: {"tool_id": "id", "edit_before": "old", "edit_after": "new", "cwd": "cwd"},
	})

	ev, err := parse(d, descriptor.HookToolPre, []byte(`{"id":"t1","old":"a","new":"b","cwd":"/ws"}`))

	require.NoError(t, err)
	require.NotNil(t, ev.Tool)
	assert.Equal(t, []string{"a", "b", "/ws"}, []string{ev.Tool.EditBefore, ev.Tool.EditAfter, ev.Tool.Cwd})
}

func TestParse_CarriesTheRawPayload(t *testing.T) {
	d := probeDescriptor(map[string]map[string]string{descriptor.HookTurnStop: {"message": "last"}})

	ev, err := parse(d, descriptor.HookTurnStop, []byte(`{"last":"x","extra":1}`))

	require.NoError(t, err)
	assert.Equal(t, "x", ev.Raw["last"])
	assert.InDelta(t, 1.0, ev.Raw["extra"], 0.0001)
}

func TestParse_ChannelSelectsItsOwnBlock(t *testing.T) {
	d := channelSplitDescriptor()

	apiPayload := []byte(`{"threadId":"api-session","item":{"type":"commandExecution","id":"api-tool"}}`)
	ev, err := parseOn(d, descriptor.HookToolPre, apiPayload, descriptor.ChannelAPI)
	require.NoError(t, err)
	assert.Equal(t, "api-session", ev.SessionID)
	require.NotNil(t, ev.Tool)
	assert.Equal(t, "api-tool", ev.Tool.ID)
	assert.Equal(t, "commandExecution", ev.Tool.Name)

	hooksPayload := []byte(`{"session_id":"hooks-session","tool_use_id":"hooks-tool","tool_name":"Bash"}`)
	ev, err = parseOn(d, descriptor.HookToolPre, hooksPayload, descriptor.ChannelHooks)
	require.NoError(t, err)
	assert.Equal(t, "hooks-session", ev.SessionID)
	require.NotNil(t, ev.Tool)
	assert.Equal(t, "hooks-tool", ev.Tool.ID)
	assert.Equal(t, "Bash", ev.Tool.Name)
}

func TestRegression_ChannelSelectionDoesNotReadTheOtherShapesFields(t *testing.T) {
	d := channelSplitDescriptor()

	apiPayload := []byte(`{"threadId":"api-session","item":{"type":"commandExecution","id":"api-tool"}}`)
	_, err := parseOn(d, descriptor.HookToolPre, apiPayload, descriptor.ChannelHooks)
	var missing *inboundcheck.RequiredFieldError
	require.ErrorAs(t, err, &missing,
		"the hooks block's session_id: path does not exist in an api-shaped payload")
	assert.Equal(t, "session_id", missing.Field)

	hooksPayload := []byte(`{"session_id":"hooks-session","tool_use_id":"hooks-tool","tool_name":"Bash"}`)
	_, err = parseOn(d, descriptor.HookToolPre, hooksPayload, descriptor.ChannelAPI)
	var mismatch *inboundcheck.VariantMismatchError
	require.ErrorAs(t, err, &mismatch,
		"the api block's item.type: discriminator does not resolve in a hooks-shaped payload")
	assert.Equal(t, string(descriptor.ChannelAPI), mismatch.Channel)
	assert.NotErrorAs(t, err, &missing,
		"a payload that is not even this block's variant must not be reported as a "+
			"missing required field")
}

func TestParse_AChannelTheEventDoesNotDeclareIsRefusedNotHalfParsed(t *testing.T) {
	d := channelSplitDescriptor()

	_, err := parseOn(d, descriptor.HookToolPre, []byte(`{}`), descriptor.Channel("oneshot"))

	assert.ErrorIs(t, err, inboundcore.ErrUndeclaredEvent)
}

func TestParse_AnUngatedEventTakesEveryDeliveryOfTheSameWireHook(t *testing.T) {
	d := idleVariantDescriptor()

	for _, message := range []string{"waiting for input", "needs permission"} {
		ev, err := parse(d, descriptor.HookNotification,
			[]byte(`{"session_id":"s1","message":"`+message+`"}`))

		require.NoError(t, err, message)
		assert.Equal(t, descriptor.HookNotification, ev.Kind)
		assert.Equal(t, message, ev.Message)
	}
}

type noOrigin struct{}

func (noOrigin) MatchInjectedPrompt(string) (
	descriptor.InjectedPromptSpec,
	bool,
) {
	return descriptor.InjectedPromptSpec{}, false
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
	return newCore(d, noOrigin{}).Parse(canonical, raw, channel)
}

func newCore(
	d *descriptor.Descriptor,
	origin inboundcore.PromptOrigin,
) inboundcore.Core {
	return inboundcore.NewCore(d, origin, resolveForTest, suggestionsForTest)
}

func resolveForTest(
	doc map[string]any,
	expr descriptor.Expr,
) (
	value any,
	found bool,
) {
	for _, branch := range expr {
		candidate, ok := mapwalk.Walk(doc, branch.Source())
		if !ok {
			continue
		}
		if !emptyForTest(candidate) {
			return candidate, true
		}
		if !found {
			value, found = candidate, true
		}
	}
	return value, found
}

func emptyForTest(value any) bool {
	text, isText := value.(string)
	if isText {
		return text == ""
	}
	return value == nil
}

func suggestionsForTest(
	_ string,
	decoded map[string]any,
) []any {
	offered, _ := decoded["permission_suggestions"].([]any)
	return offered
}
