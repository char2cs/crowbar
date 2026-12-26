package splitviewdb

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestGuarded(t *testing.T) {
	tests := []struct {
		name string
		in   string
		want string
	}{
		{"a table", "CREATE TABLE `t` (id TEXT)", "CREATE TABLE IF NOT EXISTS `t` (id TEXT)"},
		{"an index", "CREATE INDEX i ON t (id)", "CREATE INDEX IF NOT EXISTS i ON t (id)"},
		{"a unique index", "CREATE UNIQUE INDEX i ON t (id)", "CREATE UNIQUE INDEX IF NOT EXISTS i ON t (id)"},
		{"anything else", "CREATE VIEW v AS SELECT 1", "CREATE VIEW v AS SELECT 1"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			assert.Equal(t, tt.want, guarded(tt.in))
		})
	}
}
