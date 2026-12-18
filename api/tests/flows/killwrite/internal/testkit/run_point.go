package testkit

import (
	"testing"

	"github.com/char2cs/crowbar/api/tests/flows/killwrite"
	"github.com/char2cs/crowbar/api/tests/flows/killwrite/point"
	"github.com/stretchr/testify/require"
)

func RunPoint(
	t *testing.T,
	name string,
	flags ...string,
) error {
	t.Helper()
	config := Config(t, flags...)
	for _, candidate := range point.All(config) {
		if candidate.Name == name {
			return killwrite.Run(t.Context(), config, t.TempDir(), candidate)
		}
	}
	require.Failf(t, "no such point", "%q", name)
	return nil
}
