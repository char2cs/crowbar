package extension_test

import (
	"context"
	"testing"

	"github.com/char2cs/crowbar/api/internal/domain/origin"

	"github.com/stretchr/testify/require"
	"gorm.io/gorm"
)

func TestEventAtomic_EmitReachesTheEmitterInsideAHostTransaction(t *testing.T) {
	r := newRig(t)
	r.turnOn(t)
	r.guest.within = func(ctx context.Context) {
		if len(r.guest.hosts) == 0 {
			return
		}
		r.guest.within = nil
		_, err := r.guest.hosts[0].Events.Emit(ctx, "demo.changed", "{}")
		require.NoError(t, err)
	}

	_, err := r.ext.Action(context.Background(), demoID, "demo.act", origin.User(), inSpaceOne(), "{}")

	require.NoError(t, err)
	txs := r.emits.transactions()
	require.Len(t, txs, 1)
	require.IsType(t, &gorm.DB{}, txs[0])
}
