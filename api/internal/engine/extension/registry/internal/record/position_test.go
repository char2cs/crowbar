package record_test

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/char2cs/crowbar/api/internal/engine/extension/registry/internal/record"
)

func TestPositionCompare(t *testing.T) {
	tests := []struct {
		name   string
		first  record.Position
		second record.Position
		want   int
	}{
		{"bundled git before any sequence", record.Position{ID: record.ReservedID, Sequence: 9}, record.Position{ID: "a", Sequence: 1}, -1},
		{"bundled git without a sequence", record.Position{ID: record.ReservedID}, record.Position{ID: "a", Sequence: 1}, -1},
		{"earlier install first", record.Position{ID: "c", Sequence: 1}, record.Position{ID: "a", Sequence: 2}, -1},
		{"installed before unplaced", record.Position{ID: "z", Sequence: 4}, record.Position{ID: "a"}, -1},
		{"released without a sequence after a placed one", record.Position{ID: "a", Released: true}, record.Position{ID: "z", Sequence: 4}, 1},
		{"released without a sequence before unreleased", record.Position{ID: "z", Released: true}, record.Position{ID: "a"}, -1},
		{"unplaced by id", record.Position{ID: "b"}, record.Position{ID: "a"}, 1},
		{"itself", record.Position{ID: "a", Sequence: 1}, record.Position{ID: "a", Sequence: 1}, 0},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			assert.Equal(t, tt.want, tt.first.Compare(tt.second))
			assert.Equal(t, -tt.want, tt.second.Compare(tt.first))
		})
	}
}
