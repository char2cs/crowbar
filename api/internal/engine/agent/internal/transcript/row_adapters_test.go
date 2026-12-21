package transcript_test

import (
	"testing"

	modelledger "github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/ledger"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/ledger/session"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/canonical"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/domain/ledger"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/transcript/internal/fixture/mapfix"
)

func TestMap_ANotificationOrAWarningIsAMarker(
	t *testing.T,
) {
	said := map[string]string{canonical.HookNotification: ledger.MarkerNotification, canonical.HookWarning: session.MarkerWarning}
	for hook, marker := range said {
		c := mapfix.LiveChatRows(t)
		turnID := c.Typed("go")
		rows, _ := c.Mapped(canonical.Event{Kind: hook, Message: "look"}, mapfix.HooksSource())
		require.Equal(t, []modelledger.Kind{modelledger.KindMarker}, mapfix.Kinds(rows))
		assert.Equal(t, turnID, rows[0].TurnID)
		assert.Equal(t, session.Marker{Kind: marker, Detail: "look"}, mapfix.BodyOf[session.Marker](t, rows[0]))
	}
}
