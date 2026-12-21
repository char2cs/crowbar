package contract_test

import (
	"testing"

	"github.com/char2cs/crowbar/api/internal/domain/origin"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/model/ceiling"
)

func TestToolContext(t *testing.T) {
	tests := []struct {
		name     string
		provider string
	}{
		{name: "agent origin names the provider", provider: "claude"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			built, err := newContract().Tool(sampleCall(), tt.provider)

			require.NoError(t, err)
			require.Equal(t, mustOrigin(t, origin.KindAgent, tt.provider), built.Origin)
			require.Equal(t, epoch().Add(ceiling.CallWallClock), built.Deadline)
		})
	}
}

func TestToolContextRefusesAnUnnamedProvider(t *testing.T) {
	tests := []struct {
		name     string
		provider string
	}{
		{name: "empty provider"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, err := newContract().Tool(sampleCall(), tt.provider)

			require.Error(t, err)
		})
	}
}
