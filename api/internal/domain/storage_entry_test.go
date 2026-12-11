package domain_test

import (
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/domain"
)

func TestStorageEntry(t *testing.T) {
	tests := []struct {
		name  string
		entry domain.StorageEntry
		want  uint64
	}{
		{name: "zero entry has no revision", entry: domain.StorageEntry{}, want: 0},
		{name: "keeps its revision", entry: domain.StorageEntry{Value: []byte("v"), Revision: 4}, want: 4},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			require.Equal(t, tt.want, tt.entry.Revision)
		})
	}
}
