package domain_test

import (
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/domain"
)

func TestStorageOp(t *testing.T) {
	revision := uint64(2)
	tests := []struct {
		name string
		op   domain.StorageOp
		want *uint64
	}{
		{name: "unconditional", op: domain.StorageOp{Kind: domain.StorageSet, Key: "k"}, want: nil},
		{name: "conditional", op: domain.StorageOp{Kind: domain.StorageDelete, Key: "k", IfRevision: &revision}, want: &revision},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			require.Equal(t, tt.want, tt.op.IfRevision)
		})
	}
}
