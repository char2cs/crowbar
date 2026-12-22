package splitviewdb_test

import (
	"context"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/adapter/migration/internal/splitviewdb"
	"github.com/char2cs/crowbar/api/internal/testutil"
)

func TestInventory(t *testing.T) {
	h := testutil.FixtureHome(t)
	seedLegacy(t, h)

	copies, err := splitviewdb.Inventory(context.Background(), h)

	require.NoError(t, err)
	var keys []string
	for _, c := range copies {
		keys = append(keys, c.Key()+">"+c.Target)
	}
	assert.ElementsMatch(t, []string{
		"state/view.db#projects>space.db",
		"state/view.db#clients>client.db",
		"state/view.db#terminal_profiles>terminal.db",
		"state/view.db#agent_provider_preferences>agents.db",
		"state/store/chat_ledger.db#chat_ledger>agents.db",
	}, keys)
}

func TestQuoted(t *testing.T) {
	assert.Equal(t, `"a""b"`, splitviewdb.Quoted(`a"b`))
}
