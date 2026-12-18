package choicemap_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/engine/agent/descriptor"
)

func TestRegression_ASuggestionIsNeverLabelledWithARawProviderTypeName(t *testing.T) {
	d := probeDescriptor(map[string]map[string]string{descriptor.HookPermission: permissionMap()})

	raw := []byte(`{"tool_name":"Bash","permission_suggestions":[
	  {"type":"addRules","destination":"session"},
	  {"type":"addDirectories","destination":"session"},
	  {"type":"setMode","mode":"acceptEdits"},
	  {"type":"someTypeNobodyHasSeen","destination":"session"}]}`)

	ev, err := parse(d, descriptor.HookPermission, raw)

	require.NoError(t, err)
	require.NotNil(t, ev.Choice)
	require.Len(t, ev.Choice.Options, 6, "allow, deny, and all four suggestions")
	for _, option := range ev.Choice.Options {
		for _, machineName := range []string{
			"addRules", "addDirectories", "setMode", "someTypeNobodyHasSeen",
		} {
			assert.NotEqual(t, machineName, option.Label,
				"a provider's own type value must never reach a label")
			assert.NotContains(t, option.Label, machineName)
		}
	}
	assert.Equal(t, "Add a permanent rule for this", ev.Choice.Options[2].Label)
	assert.Equal(t, "A broader permission than this one", ev.Choice.Options[5].Label,
		"a type nobody has captured takes the declared generic text, not its own name")
}

func TestParse_ASuggestionWithNoDeclaredWordsIsSkipped(t *testing.T) {
	d := probeDescriptor(map[string]map[string]string{
		descriptor.HookPermission: {
			"tool_name": "tool_name", "suggestions": "permission_suggestions",
			"suggestion_type": "type",
		},
	})

	ev, err := parse(d, descriptor.HookPermission,
		[]byte(`{"tool_name":"Bash","permission_suggestions":[{"type":"addRules"}]}`))

	require.NoError(t, err)
	require.NotNil(t, ev.Choice)
	assert.Len(t, ev.Choice.Options, 2, "allow and deny, and nothing nameless beside them")
}

func TestParse_AnUntypedSuggestionTakesTheDeclaredGenericWords(t *testing.T) {
	d := probeDescriptor(map[string]map[string]string{descriptor.HookPermission: permissionMap()})
	raw := []byte(`{"tool_name":"Bash","permission_suggestions":[{"destination":"session"}]}`)

	ev, err := parse(d, descriptor.HookPermission, raw)

	require.NoError(t, err)
	require.NotNil(t, ev.Choice)
	require.Len(t, ev.Choice.Options, 3)
	assert.Equal(t, "A broader permission than this one", ev.Choice.Options[2].Label)
}

func TestParse_ASuggestionsExactGrantReadsInWords(t *testing.T) {
	m := permissionMap()
	m["suggestion_description"] = "mode"
	m["suggestion_label.setMode.acceptEdits"] = "Accept every edit for the rest of this session"
	fields := fieldMap(m)

	ev, err := parse(descriptorWithFields(descriptor.HookPermission, fields), descriptor.HookPermission, []byte(permissionPayload))
	require.NoError(t, err)

	require.Len(t, ev.Choice.Options, 4)
	assert.Equal(t, "Accept every edit for the rest of this session", ev.Choice.Options[3].Label)
	assert.Empty(t, ev.Choice.Options[3].Description)
}

const permissionPayload = `{
  "session_id":"s1","prompt_id":"81899da5","permission_mode":"default",
  "hook_event_name":"PermissionRequest","tool_name":"Bash",
  "tool_input":{"command":"touch PROOF","description":"Create proof control file"},
  "permission_suggestions":[
    {"type":"addDirectories","directories":["/proof"],"destination":"session"},
    {"type":"setMode","mode":"acceptEdits","destination":"session"}]}`
