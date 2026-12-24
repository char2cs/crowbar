package testkit

import (
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/tests/flows/killwrite"
	"github.com/char2cs/crowbar/api/tests/flows/killwrite/point"
)

func RunPoint(
	t *testing.T,
	name string,
	names ...string,
) error {
	t.Helper()
	config := Config(t, names...)
	for _, candidate := range point.All(config) {
		if candidate.Name == name {
			reached, err := killwrite.Run(t.Context(), config, t.TempDir(), candidate)
			t.Logf("point %q reached %d commits", name, reached)
			return err
		}
	}
	require.Failf(t, "no such point", "%q", name)
	return nil
}
