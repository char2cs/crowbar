package contract_test

import (
	"context"
	"errors"
	"testing"

	"github.com/stretchr/testify/require"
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
			memory := newMemoryStorage()
			memory.failure = tt.failure

			result, err := newStorage(memory).BlobDelete(context.Background(), "k")

			require.NoError(t, err)
			require.Equal(t, tt.failed, result.Failed)
		})
	}
}
