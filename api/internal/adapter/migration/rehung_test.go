package migration

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/char2cs/crowbar/api/internal/core/migrate"
)

func TestWithRehung(t *testing.T) {
	tests := []struct {
		name string
		row  LegacyRow
		want migrate.Counts
	}{
		{"rehung row is counted", LegacyRow{Fate: FateRehungToRoot}, migrate.Counts{countRehung: 1, "moved": 2}},
		{"other row keeps the counts", LegacyRow{}, migrate.Counts{"moved": 2}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			assert.Equal(t, tt.want, withRehung(migrate.Counts{"moved": 2}, tt.row))
		})
	}
}
