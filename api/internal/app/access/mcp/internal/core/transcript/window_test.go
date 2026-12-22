package transcript_test

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/char2cs/crowbar/api/internal/app/access/mcp/internal/core/transcript"
)

func TestRecent(t *testing.T) {
	tests := []struct {
		name   string
		total  int
		offset int
		limit  int
		start  int
		end    int
		note   string
	}{
		{name: "nothing", note: ""},
		{name: "everything", total: 3, end: 3, note: "Showing all 3 turns, oldest first.\n"},
		{name: "past the start", total: 3, offset: 9, note: "No turns at that offset; there are 3 in total. Call read with offset below 3.\n"},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got := transcript.Recent(tc.total, tc.offset, tc.limit)

			assert.Equal(t, tc.start, got.Start)
			assert.Equal(t, tc.end, got.End)
			assert.Equal(t, tc.note, transcript.Note("turns", "read", got))
		})
	}
}
