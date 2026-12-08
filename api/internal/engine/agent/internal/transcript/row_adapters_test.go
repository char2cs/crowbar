package transcript_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/domain/ledger"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model"
)

func TestMap_ANotificationOrAWarningIsAMarker(
	t *testing.T,
) {
	said := map[string]string{model.HookNotification: ledger.MarkerNotification, model.HookWarning: ledger.MarkerWarning}
	for hook, marker := range said {
		c := liveChatRows(t)
		turnID := c.typed("go")
		rows, _ := c.mapped(model.CanonicalEvent{Kind: hook, Message: "look"}, hooksSource())
		require.Equal(t, []ledger.Kind{ledger.KindMarker}, kinds(rows))
		assert.Equal(t, turnID, rows[0].TurnID)
		assert.Equal(t, ledger.Marker{Kind: marker, Detail: "look"}, bodyOf[ledger.Marker](t, rows[0]))
	}
}
