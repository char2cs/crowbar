package subagent_test

import (
	"testing"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/canonical/tool"

	"github.com/stretchr/testify/assert"

	"github.com/char2cs/crowbar/api/internal/domain/ledger"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/transcript/internal/fixture/tooldifffix"
)

func TestSubagentScope_ASpawningCallNamesTheScopeItSpawnsAndAnyOtherCallTheOneItAddresses(
	t *testing.T,
) {
	for name, tc := range map[string]struct {
		kind      string
		spawns    string
		addresses string
		wantSpawn string
		wantAddr  string
	}{
		"a spawning call":     {ledger.ToolKindSubagent, "A", "B", "A", ""},
		"an addressing call":  {"execute", "A", "B", "", "B"},
		"a call with neither": {"read", "", "", "", ""},
	} {
		t.Run(name, func(
			t *testing.T,
		) {
			call := tooldifffix.StartedTool(t, &tool.Event{
				ID: "t1", Kind: tc.kind, SpawnsScope: tc.spawns, AddressesScope: tc.addresses,
			})

			assert.Equal(t, tc.wantSpawn, call.SpawnsScope)
			assert.Equal(t, tc.wantAddr, call.AddressesScope)
		})
	}
}
