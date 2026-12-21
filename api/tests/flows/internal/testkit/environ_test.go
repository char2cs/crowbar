package testkit_test

import (
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/tests/flows/internal/testkit"
)

func TestEnvironLookup(t *testing.T) {
	tests := []struct {
		name      string
		key       string
		wantValue string
		wantFound bool
	}{
		{name: "present", key: "HOME", wantValue: "/h", wantFound: true},
		{name: "absent", key: "NOPE"},
	}
	environ := testkit.Environ{"HOME": "/h"}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			value, found := environ.Lookup(tc.key)
			require.Equal(t, tc.wantValue, value)
			require.Equal(t, tc.wantFound, found)
			require.Equal(t, tc.wantValue, environ.Get(tc.key))
		})
	}
}
