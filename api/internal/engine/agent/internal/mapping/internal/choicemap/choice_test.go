package choicemap_test

import (
	"strconv"
	"strings"
	"testing"

	modelcanonical "github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/canonical"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/canonical/choice"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/lifecycle/capability"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/mapping/internal/inboundcheck"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/mapping/internal/inboundcore"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/mapping/internal/telemetrymap"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/engine/agent/descriptor"
)

func mergeMap(
	base map[string]string,
	extra map[string]string,
) (out map[string]string) {
	out = make(map[string]string, len(base)+len(extra))
	for k, v := range base {
		out[k] = v
	}
	for k, v := range extra {
		out[k] = v
	}
	return out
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

func TestParse_PermissionCarriesTheWholePrompt(t *testing.T) {
	fields := fieldMap(permissionMap())
	fields["suggestion_description"] = descriptor.Paths("mode", "destination")
	d := descriptorWithFields(descriptor.HookPermission, fields)

	ev, err := parse(d, descriptor.HookPermission, []byte(permissionPayload))

	require.NoError(t, err)
	require.NotNil(t, ev.Interrupt, "a permission is still an interruption")
	assert.Equal(t, modelcanonical.InterruptPermission, ev.Interrupt.Kind)

	require.NotNil(t, ev.Choice)
	assert.Equal(t, choice.KindToolPermission, ev.Choice.Kind)
	assert.Equal(t, "81899da5", ev.Choice.PromptID)
	assert.Equal(t, "Bash", ev.Choice.ToolName)
	assert.Equal(t, "Bash", ev.Choice.Title)

	require.Len(t, ev.Choice.Options, 4, "allow, deny, and both suggestions")
	assert.Equal(t, choice.OptionAllow, ev.Choice.Options[0].Kind)
	assert.Equal(t, choice.OptionDeny, ev.Choice.Options[1].Kind)
	assert.Equal(t, choice.OptionSuggestion, ev.Choice.Options[2].Kind)
	assert.Equal(t, "Allow this directory from now on", ev.Choice.Options[2].Label)
	assert.Equal(t, "session", ev.Choice.Options[2].Description,
		"the alternation falls through to destination when the suggestion has no mode")
	assert.Equal(t, "Switch to a more permissive mode", ev.Choice.Options[3].Label)
	assert.Equal(t, "acceptEdits", ev.Choice.Options[3].Description)
	assert.Empty(t, ev.Choice.Questions, "a permission asks nothing beyond may-I")
}

func TestParse_PermissionNamesTheCallItIsAskedAbout(t *testing.T) {
	fields := fieldMap(permissionMap())
	fields["tool_target"] = descriptor.Paths("tool_input.file_path", "tool_input.command")
	fields["mcp_server"] = descriptor.Paths("mcp_server.name")
	d := descriptorWithFields(descriptor.HookPermission, fields)

	bash, err := parse(d, descriptor.HookPermission, []byte(permissionPayload))
	require.NoError(t, err)
	assert.Equal(t, "touch PROOF", bash.Choice.ToolTarget)
	assert.JSONEq(t, `{"command":"touch PROOF","description":"Create proof control file"}`, string(bash.Choice.ToolInput))
	assert.Empty(t, bash.Choice.MCPServer)

	mcp, err := parse(d, descriptor.HookPermission, []byte(
		`{"tool_name":"mcp__echo__shout","tool_input":{"text":"hi"},"mcp_server":{"name":"echo","source":"dynamic"}}`,
	))
	require.NoError(t, err)
	assert.Equal(t, "echo", mcp.Choice.MCPServer)
	assert.JSONEq(t, `{"text":"hi"}`, string(mcp.Choice.ToolInput))
}

func TestParse_PermissionOffersNoToolCallID(t *testing.T) {
	d := probeDescriptor(map[string]map[string]string{
		descriptor.HookPermission: mergeMap(permissionMap(), map[string]string{"tool_id": "tool_use_id"}),
	})

	ev, err := parse(d, descriptor.HookPermission, []byte(permissionPayload))

	require.NoError(t, err)
	require.NotNil(t, ev.Choice)
	assert.Nil(t, ev.Tool, "a permission is not a tool invocation")
}

func TestParse_ElicitationCarriesTheServerModeAndSchema(t *testing.T) {
	d := probeDescriptor(map[string]map[string]string{
		descriptor.HookElicitation: {
			"session_id": "session_id", "message": "message",
			"mcp_server": "mcp_server_name", "mode": "mode", "schema": "requested_schema",
		},
	})
	raw := []byte(`{"hook_event_name":"Elicitation","mcp_server_name":"spike",
	  "message":"do you prefer A or B?","mode":"form",
	  "requested_schema":{"type":"object","properties":{"choice":{"type":"string",
	  "enum":["A","B"]}},"required":["choice"]}}`)

	ev, err := parse(d, descriptor.HookElicitation, raw)

	require.NoError(t, err)
	require.NotNil(t, ev.Interrupt)
	assert.Equal(t, modelcanonical.InterruptElicitation, ev.Interrupt.Kind,
		"the elicitation interruption kind must actually be produced")
	require.NotNil(t, ev.Choice)
	assert.Equal(t, choice.KindElicitation, ev.Choice.Kind)
	assert.Equal(t, "spike", ev.Choice.Title)
	assert.Equal(t, "do you prefer A or B?", ev.Choice.Question)
	assert.Equal(t, "form", ev.Choice.Mode)
	assert.Contains(t, string(ev.Choice.Schema), `"enum":["A","B"]`)
	assert.Empty(t, ev.Choice.Options,
		"an elicitation offers a schema, and inventing buttons from it would be a guess")
}

func TestParse_ADescriptorMappingNoChoiceVocabularyReportsNoPrompt(t *testing.T) {
	d := probeDescriptor(map[string]map[string]string{
		descriptor.HookPermission: {"session_id": "session_id", "message": "tool_name"},
	})

	ev, err := parse(d, descriptor.HookPermission, []byte(permissionPayload))

	require.NoError(t, err)
	assert.Nil(t, ev.Choice, "no choice vocabulary declared, so no prompt is reported")
	require.NotNil(t, ev.Interrupt)
	assert.Equal(t, modelcanonical.InterruptPermission, ev.Interrupt.Kind)
	assert.Equal(t, "Bash", ev.Interrupt.Detail, "and the previous behaviour is untouched")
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

func TestParse_AnAbsurdOptionListIsCapped(t *testing.T) {
	d := probeDescriptor(map[string]map[string]string{descriptor.HookPermission: permissionMap()})
	options := make([]string, 0, 100)
	suggestions := make([]string, 0, 100)
	for i := range 100 {
		options = append(options, `{"label":"opt`+strconv.Itoa(i)+`"}`)
		suggestions = append(suggestions, `{"type":"sug`+strconv.Itoa(i)+`"}`)
	}

	question, err := parse(d, descriptor.HookPermission, []byte(
		`{"tool_name":"AskUserQuestion","tool_input":{"questions":[{"question":"q",
		 "options":[`+strings.Join(options, ",")+`]}]}}`,
	))
	require.NoError(t, err)
	require.NotNil(t, question.Choice)
	require.Len(t, question.Choice.Questions, 1)
	assert.Len(t, question.Choice.Questions[0].Options, 32)

	permission, err := parse(d, descriptor.HookPermission, []byte(
		`{"tool_name":"Bash","permission_suggestions":[`+strings.Join(suggestions, ",")+`]}`,
	))
	require.NoError(t, err)
	require.NotNil(t, permission.Choice)
	assert.Len(t, permission.Choice.Options, 34, "allow and deny, then the capped suggestions")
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

func TestParse_AskChannelSelectsItsOwnBlock(t *testing.T) {
	d := permissionChannelSplitDescriptor()

	apiPayload := []byte(`{"threadId":"api-session","reason":"api reason","tool":"api-tool"}`)
	ev, err := parseOn(d, descriptor.HookPermission, apiPayload, descriptor.ChannelAPI)
	require.NoError(t, err)
	assert.Equal(t, "api-session", ev.SessionID)
	assert.Equal(t, "api reason", ev.Message)
	require.NotNil(t, ev.Choice)
	assert.Equal(t, "api-tool", ev.Choice.ToolName)

	hooksPayload := []byte(
		`{"session_id":"hooks-session","message":"hooks message","tool_name":"hooks-tool"}`,
	)
	ev, err = parseOn(d, descriptor.HookPermission, hooksPayload, descriptor.ChannelHooks)
	require.NoError(t, err)
	assert.Equal(t, "hooks-session", ev.SessionID)
	assert.Equal(t, "hooks message", ev.Message)
	require.NotNil(t, ev.Choice)
	assert.Equal(t, "hooks-tool", ev.Choice.ToolName)
}

var _ capability.CapabilitiesChannels = telemetrymap.SurfaceTelemetry(telemetrymap.TelemetryOnSurface)
