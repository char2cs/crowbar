package storage_test

import (
	"testing"

	"github.com/char2cs/crowbar/api/internal/domain/storage"

	"github.com/stretchr/testify/require"
)

func TestStorageOpKind(t *testing.T) {
	tests := []struct {
		name string
		kind storage.OpKind
		want string
	}{
		{name: "set", kind: storage.Set, want: "set"},
		{name: "delete", kind: storage.Delete, want: "delete"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			require.Equal(t, tt.want, string(tt.kind))
		})
	}
}
