package migration_test

import (
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/tests/migration"
)

func TestRealCopySource(t *testing.T) {
	cases := []struct {
		name     string
		value    string
		provided bool
	}{
		{"unset", "", false},
		{"set", "/srv/store-copy", true},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			t.Setenv(migration.RealCopyEnv, tc.value)
			dir, provided := migration.RealCopySource()
			require.Equal(t, tc.provided, provided)
			require.Equal(t, tc.value, dir)
		})
	}
}
