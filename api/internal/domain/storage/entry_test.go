package storage_test

import (
	"testing"

	"github.com/char2cs/crowbar/api/internal/domain/storage"

	"github.com/stretchr/testify/require"
)

func TestStorageEntry(t *testing.T) {
	tests := []struct {
		name  string
		entry storage.Entry
		want  uint64
	}{
		{name: "zero entry has no revision", entry: storage.Entry{}, want: 0},
		{name: "keeps its revision", entry: storage.Entry{Value: []byte("v"), Revision: 4}, want: 4},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			require.Equal(t, tt.want, tt.entry.Revision)
		})
	}
}
