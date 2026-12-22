package contract_test

import (
	"testing"

	domainevent "github.com/char2cs/crowbar/api/internal/domain/event"

	"github.com/stretchr/testify/require"
)

func TestEventContext(t *testing.T) {
	tests := []struct {
		name  string
		event string
	}{
		{name: "event origin is never user", event: "thread.created"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			built, err := newContract().Event(sampleCall(), tt.event)

			require.NoError(t, err)
			require.Equal(t, mustOrigin(t, domainevent.OriginKindEvent, tt.event), built.Origin)
			require.False(t, built.Origin.IsUser())
			require.Equal(t, sampleCall().IdempotencyKey, built.IdempotencyKey)
		})
	}
}

func TestEventContextRefusesAnUnnamedEvent(t *testing.T) {
	tests := []struct {
		name  string
		event string
	}{
		{name: "empty event"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, err := newContract().Event(sampleCall(), tt.event)

			require.Error(t, err)
		})
	}
}
