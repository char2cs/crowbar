package inboundcore_test

import (
	"context"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"

	modelcanonical "github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/canonical"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/lifecycle/capability"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/mapping/internal/inboundcheck"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/mapping/internal/inboundcore"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/mapping/internal/telemetrymap"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/engine/agent/descriptor"
)

func permissionMap() map[string]string {
	return map[string]string{
		"session_id":      "session_id",
		"message":         "tool_name",
		"prompt_id":       "prompt_id",
		"tool_name":       "tool_name",
		"tool_input":      "tool_input",
		"suggestions":     "permission_suggestions",
		"suggestion_type": "type",

		"suggestion_label.addRules":       "Add a permanent rule for this",
		"suggestion_label.addDirectories": "Allow this directory from now on",
		"suggestion_label.setMode":        "Switch to a more permissive mode",
		"suggestion_label.default":        "A broader permission than this one",
		"questions":                       "tool_input.questions",
		"question_title":                  "header",
		"question_text":                   "question",
		"question_options":                "options",
		"question_multi":                  "multiSelect",
		"option_label":                    "label",
		"option_description":              "description",
	}
}

const permissionPayload = `{
  "session_id":"s1","prompt_id":"81899da5","permission_mode":"default",
  "hook_event_name":"PermissionRequest","tool_name":"Bash",
  "tool_input":{"command":"touch PROOF","description":"Create proof control file"},
  "permission_suggestions":[
    {"type":"addDirectories","directories":["/proof"],"destination":"session"},
    {"type":"setMode","mode":"acceptEdits","destination":"session"}]}`

const threeQuestionPayload = `{
  "session_id":"s1","prompt_id":"p3","hook_event_name":"PermissionRequest",
  "tool_name":"AskUserQuestion",
  "tool_input":{"questions":[
    {"question":"Which language?","header":"Language","multiSelect":false,
     "options":[{"label":"Go","description":"the daemon"},{"label":"TypeScript"}]},
    {"question":"Which databases?","header":"Storage","multiSelect":true,
     "options":[{"label":"SQLite"},{"label":"Postgres"},{"label":"Redis"}]},
    {"question":"Deploy where?","header":"Target","multiSelect":false,
     "options":[{"label":"Local"},{"label":"Cloud"}]}]}}`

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

func descriptorWithFields(
	canonical string,
	fields descriptor.FieldMap,
) (d *descriptor.Descriptor) {
	d = &descriptor.Descriptor{ID: "probe", Events: map[string]descriptor.EventSpec{
		canonical: {In: descriptor.WireRef{canonical}, Map: fields},
	}}
	d.Runtime.Hooks.Format = "json"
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
	return inboundcore.NewCore(d, noOrigin{}).Parse(canonical, raw, channel)
}

const fixtureRoot = "../../../protocol/testdata/fixtures"

type declaredOrigin struct {
	prompts []descriptor.InjectedPromptSpec
}

func (o declaredOrigin) MatchInjectedPrompt(prompt string) (
	generic descriptor.InjectedPromptSpec,
	matched bool,
) {
	body := strings.TrimLeft(prompt, " \t\r\n")
	if body == "" {
		return descriptor.InjectedPromptSpec{}, false
	}
	inner := unwrapped(body)
	for _, p := range o.prompts {
		if !opens(p, body) && !opens(p, inner) {
			continue
		}
		if p.Kind != "" {
			return p, true
		}
		if !matched {
			generic, matched = p, true
		}
	}
	return generic, matched
}

func opens(
	p descriptor.InjectedPromptSpec,
	text string,
) bool {
	if text == "" {
		return false
	}
	if p.Needle != "" {
		return strings.HasPrefix(text, p.Needle)
	}
	return p.Match.Matches(text)
}

func unwrapped(body string) string {
	end := strings.IndexByte(body, '>')
	if end < 0 || !strings.HasPrefix(body, "<") {
		return ""
	}
	if strings.ContainsAny(body[:end], "\r\n") {
		return ""
	}
	return strings.TrimLeft(body[end+1:], " \t\r\n")
}

func fixturePayload(
	t *testing.T,
	d *descriptor.Descriptor,
	provider string,
	channel descriptor.Channel,
	event string,
	fixture string,
) []byte {
	t.Helper()
	raw, err := os.ReadFile(filepath.Join(fixtureRoot, provider, fixture))
	require.NoError(t, err)
	if channel != descriptor.ChannelAPI {
		return raw
	}
	var frame map[string]any
	require.NoError(t, json.Unmarshal(raw, &frame))
	params, ok := frame["params"].(map[string]any)
	require.True(t, ok, fixture)
	method, _ := frame["method"].(string)
	if block := d.Events[event].API; block != nil {
		for k, v := range block.ByWire[method] {
			params[k] = v
		}
	}
	payload, err := json.Marshal(params)
	require.NoError(t, err)
	return payload
}

func goldenCases(
	t *testing.T,
	provider string,
) (
	cases map[string]json.RawMessage,
) {
	t.Helper()
	golden, err := os.ReadFile(filepath.Join("testdata", "inbound", provider+".json"))
	require.NoError(t, err)
	require.NoError(t, json.Unmarshal(golden, &cases))
	return cases
}

func encodedOutcome(
	event modelcanonical.Event,
	err error,
) []byte {
	if err != nil {
		out, _ := json.Marshal(map[string]string{"error": err.Error()})
		return out
	}
	out, _ := json.Marshal(event)
	return out
}

func assertGolden(
	t *testing.T,
	provider string,
) {
	t.Helper()
	d, err := descriptor.New("").Get(context.Background(), provider, nil)
	require.NoError(t, err)
	inbound := inboundcore.NewCore(d, declaredOrigin{prompts: d.InjectedPrompts})
	for key, want := range goldenCases(t, provider) {
		t.Run(key, func(t *testing.T) {
			parts := strings.SplitN(key, "/", 4)
			channel := descriptor.Channel(parts[1])
			payload := fixturePayload(t, d, provider, channel, parts[2], parts[3])

			event, err := inbound.Parse(parts[2], payload, channel)

			assert.JSONEq(t, string(want), string(encodedOutcome(event, err)))
		})
	}
}

func TestInbound_EveryRecordedFixtureYieldsTheDevelopCanonicalEvent(t *testing.T) {
	for _, provider := range []string{"claude", "codex"} {
		t.Run(provider, func(t *testing.T) {
			assertGolden(t, provider)
		})
	}
}

var _ capability.CapabilitiesChannels = telemetrymap.SurfaceTelemetry(telemetrymap.TelemetryOnSurface)
