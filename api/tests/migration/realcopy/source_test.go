package realcopy_test

import (
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/tests/migration/realcopy"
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
			t.Setenv(realcopy.Env, tc.value)
			dir, provided := realcopy.Source()
			require.Equal(t, tc.provided, provided)
			require.Equal(t, tc.value, dir)
		})
	}
}
