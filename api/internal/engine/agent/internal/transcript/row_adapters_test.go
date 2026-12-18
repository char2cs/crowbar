package transcript_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/domain/ledger"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/transcript/internal/fixture/mapfix"
)

func TestMap_ANotificationOrAWarningIsAMarker(
	t *testing.T,
) {
	said := map[string]string{model.HookNotification: ledger.MarkerNotification, model.HookWarning: ledger.MarkerWarning}
	for hook, marker := range said {
		c := mapfix.LiveChatRows(t)
		turnID := c.Typed("go")
		rows, _ := c.Mapped(model.CanonicalEvent{Kind: hook, Message: "look"}, mapfix.HooksSource())
		require.Equal(t, []ledger.Kind{ledger.KindMarker}, mapfix.Kinds(rows))
		assert.Equal(t, turnID, rows[0].TurnID)
		assert.Equal(t, ledger.Marker{Kind: marker, Detail: "look"}, mapfix.BodyOf[ledger.Marker](t, rows[0]))
	}
}
