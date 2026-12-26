package retire

import (
	"testing"

	"github.com/stretchr/testify/require"
)

func TestOperationStateOpen(t *testing.T) {
	tests := []struct {
		state string
		want  bool
	}{
		{state: operationAccepted, want: true},
		{state: operationRunning, want: true},
		{state: operationSucceeded, want: false},
		{state: "failed", want: false},
	}
	for _, tt := range tests {
		t.Run(tt.state, func(t *testing.T) {
			require.Equal(t, tt.want, operationState{State: tt.state}.open())
		})
	}
}
