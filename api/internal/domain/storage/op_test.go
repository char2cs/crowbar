package storage_test

import (
	"testing"

	"github.com/char2cs/crowbar/api/internal/domain/storage"

	"github.com/stretchr/testify/require"
)

func TestStorageOp(t *testing.T) {
	revision := uint64(2)
	tests := []struct {
		name string
		op   storage.Op
		want *uint64
	}{
		{name: "unconditional", op: storage.Op{Kind: storage.Set, Key: "k"}, want: nil},
		{name: "conditional", op: storage.Op{Kind: storage.Delete, Key: "k", IfRevision: &revision}, want: &revision},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			require.Equal(t, tt.want, tt.op.IfRevision)
		})
	}
}
