package journal_test

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/char2cs/crowbar/api/internal/domain/event/journal"
)

func TestCursor_Covers(t *testing.T) {
	cursor := journal.Cursor{"outbox": 5}
	tests := []struct {
		name   string
		source string
		seq    int64
		want   bool
	}{
		{"older", "outbox", 4, true},
		{"equal", "outbox", 5, true},
		{"newer", "outbox", 6, false},
		{"unknown source", "presence", 1, false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			assert.Equal(t, tt.want, cursor.Covers(tt.source, tt.seq))
		})
	}
}
