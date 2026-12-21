package outcome_test

import (
	"errors"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/contract/outcome"
)

func TestStorageResultCarriesSuccessOrFailureNeverATrap(t *testing.T) {
	tests := []struct {
		name    string
		failure error
		failed  bool
	}{
		{name: "success", failed: false},
		{name: "failure", failure: errors.New("disk"), failed: true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			require.Equal(t, tt.failed, outcome.SettledUnit(tt.failure).Failed)
			require.Equal(t, tt.failed, outcome.Settled2("ok", tt.failure).Failed)
		})
	}
}
