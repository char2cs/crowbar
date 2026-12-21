package payload_test

import (
	"encoding/json"
	"strings"
	"testing"
	"unicode/utf8"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/ledger/session"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/canonical"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/canonical/choice"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/transcript/internal/fixture/mapfix"
)

func TestMap_AnElicitationCarriesWhatItSaid(
	t *testing.T,
) {
	c := mapfix.LiveChatRows(t)
	c.Typed("go")

	rows, _ := c.Mapped(canonical.Event{
		Kind:      canonical.HookElicitation,
		Interrupt: &canonical.InterruptEvent{Detail: "a server asks"},
	}, mapfix.HooksSource())

	ask := mapfix.BodyOf[session.Ask](t, rows[0])
	assert.Equal(t, "a server asks", ask.Detail)
	assert.Empty(t, ask.Kind, "offering no choice, it is no card")
}

const maxAskInput = 16 << 10

func TestMap_AnAskKeepsItsCallsInputUpToABound(
	t *testing.T,
) {
	small := `{"file_path":"a.go"}`
	big := `{"content":"` + strings.Repeat("é", maxAskInput) + `"}`
	for name, tc := range map[string]askInputCase{
		"small": {small, false}, "too big": {big, true},
		"escaped as HTML": {strings.Repeat("<", 20<<10), true}, "escaped by JSON": {strings.Repeat("\x01", 20<<10), true},
		"JSON its escapes grow past the bound": {`{"content":"` + strings.Repeat("<", 4<<10) + `"}`, true},
	} {
		t.Run(name, func(
			t *testing.T,
		) {
			assertAskInput(t, small, tc)
		})
	}
}

type askInputCase struct {
	input string
	cut   bool
}

func assertAskInput(
	t *testing.T,
	small string,
	tc askInputCase,
) {
	t.Helper()
	input, cut := tc.input, tc.cut
	c := mapfix.LiveChatRows(t)
	c.Typed("go")

	rows, _ := c.Mapped(mapfix.Permission(choice.Prompt{
		Kind: "tool_permission", ToolName: "Write", ToolTarget: "a.go", MCPServer: "echo", ToolInput: []byte(input),
	}), mapfix.HooksSource())

	a := mapfix.BodyOf[session.Ask](t, rows[0])
	assert.Equal(t, "a.go", a.ToolTarget)
	assert.Equal(t, "echo", a.MCPServer)
	assert.Equal(t, cut, a.ToolInputTruncated)
	if !cut {
		assert.JSONEq(t, small, string(a.ToolInput))
		return
	}
	var lead string
	require.NoError(t, json.Unmarshal(a.ToolInput, &lead), "a cut input is its leading text")
	assert.LessOrEqual(t, len(a.ToolInput), maxAskInput, "the bound is on the bytes kept")
	assert.NotEmpty(t, lead)
	assert.True(t, utf8.ValidString(lead), "never cut inside a character")
	assert.True(t, strings.HasPrefix(input, lead))
}
