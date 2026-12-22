package chatimport_test

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/char2cs/crowbar/api/internal/adapter/store/legacy/chatimport"
	"github.com/char2cs/crowbar/api/internal/core/migrate/tally"
)

func recorded(
	marks map[string]tally.Counts,
	notes map[string]tally.Note,
) chatimport.Recorded {
	return chatimport.Recorded{
		Marked: func(key string) (
			tally.Counts,
			bool,
		) {
			c, ok := marks[key]
			return c, ok
		},
		Noted: func(key string) (
			tally.Note,
			bool,
		) {
			n, ok := notes[key]
			return n, ok
		},
	}
}

func TestRecordedOwed(t *testing.T) {
	converted := map[string]tally.Counts{"c": {chatimport.LegacyRecords: 2}}
	tests := []struct {
		name  string
		marks map[string]tally.Counts
		notes map[string]tally.Note
		now   int64
		want  chatimport.Duty
	}{
		{name: "new chat", now: 2, want: chatimport.DutyConvert},
		{
			name:  "skipped by this converter",
			notes: map[string]tally.Note{chatimport.SkippedKey("c"): {Counts: tally.Counts{"converter": chatimport.ConverterVersion}}},
			now:   2,
			want:  chatimport.DutyNone,
		},
		{name: "unchanged", marks: converted, now: 2, want: chatimport.DutyNone},
		{name: "grown", marks: converted, now: 3, want: chatimport.DutyCatchUp},
		{
			name:  "growth already looked at",
			marks: converted,
			notes: map[string]tally.Note{chatimport.ChangedKey("c"): {Counts: tally.Counts{chatimport.LegacyRecords: 3}}},
			now:   3,
			want:  chatimport.DutyNone,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			assert.Equal(t, tt.want, recorded(tt.marks, tt.notes).Owed("c", tt.now))
		})
	}
}
