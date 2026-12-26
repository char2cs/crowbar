package snapshot

import (
	"testing"

	"github.com/stretchr/testify/assert"

	migratetally "github.com/char2cs/crowbar/api/internal/core/migrate/tally"
)

func TestWithRehung(t *testing.T) {
	tests := []struct {
		name string
		row  Row
		want migratetally.Counts
	}{
		{"rehung row is counted", Row{Fate: FateRehungToRoot}, migratetally.Counts{CountRehung: 1, "moved": 2}},
		{"other row keeps the counts", Row{}, migratetally.Counts{"moved": 2}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			assert.Equal(t, tt.want, WithRehung(migratetally.Counts{"moved": 2}, tt.row))
		})
	}
}
