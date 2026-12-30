package carried_test

import (
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/tests/flows/carried"
)

func TestConfigFromEnv(
	t *testing.T,
) {
	all := map[string]string{carried.EnvFirst: "a", carried.EnvUpdate: "b", carried.EnvWidened: "c"}
	tests := []struct {
		name string
		set  map[string]string
		want error
	}{
		{name: "all three binaries", set: all},
		{name: "none", set: map[string]string{}, want: carried.ErrIncomplete},
		{name: "one missing", set: map[string]string{carried.EnvFirst: "a", carried.EnvUpdate: "b"}, want: carried.ErrIncomplete},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(
			t *testing.T,
		) {
			_, err := carried.ConfigFromEnv(lookupIn(tt.set))

			require.ErrorIs(t, err, tt.want)
		})
	}
}

func lookupIn(
	set map[string]string,
) func(name string) string {
	return func(name string) string {
		return set[name]
	}
}
