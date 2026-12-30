package broker_test

import (
	"context"
	"log/slog"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/engine/extension/broker"
)

func TestNewAlarm_RingsForAMomentAlreadyPast(t *testing.T) {
	timer, err := broker.NewAlarm()
	require.NoError(t, err)
	defer func() { require.NoError(t, timer.Close()) }()

	require.NoError(t, timer.Arm(time.Unix(1, 0)))

	<-timer.Fired()
}

func TestNewZone_ReadsAWallTimeInTheComputersZone(t *testing.T) {
	ctx, stop := context.WithCancel(t.Context())
	defer stop()
	local, err := broker.NewZone(ctx, slog.New(slog.DiscardHandler))
	require.NoError(t, err)

	moment, err := local.Resolve("2026-06-01T09:00")

	require.NoError(t, err)
	assert.Equal(t, "2026-06-01T09:00", local.Wall(moment))
}
