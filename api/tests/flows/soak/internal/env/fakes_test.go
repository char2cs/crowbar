package env_test

import (
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/tests/flows/soak/internal/env"
)

func TestRequireFakes(t *testing.T) {
	tests := []struct {
		name    string
		fakes   string
		wantErr error
	}{
		{name: "unset refuses", wantErr: env.ErrNoFakes},
		{name: "set passes", fakes: t.TempDir()},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Setenv("CROWBAR_FLOWS_FAKES", tt.fakes)

			err := env.RequireFakes()

			require.ErrorIs(t, err, tt.wantErr)
		})
	}
}
