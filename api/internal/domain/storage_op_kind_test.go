package domain_test

import (
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/domain"
)

func TestStorageOpKind(t *testing.T) {
	tests := []struct {
		name string
		kind domain.StorageOpKind
		want string
	}{
		{name: "set", kind: domain.StorageSet, want: "set"},
		{name: "delete", kind: domain.StorageDelete, want: "delete"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			require.Equal(t, tt.want, string(tt.kind))
		})
	}
}
