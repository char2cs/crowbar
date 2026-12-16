package killwrite_test

import (
	"os"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/tests/flows/killwrite"
)

func TestKillWrite_SurvivesAKillAtEveryCommit(t *testing.T) {
	config, err := killwrite.ConfigFromEnv(os.Getenv)
	if err != nil {
		t.Skipf("the kill-at-every-write suite drives a built crowbar: %v", err)
	}
	for _, point := range killwrite.Points(config) {
		t.Run(point.Name, func(t *testing.T) {
			require.NoError(t, killwrite.Run(t.Context(), config, t.TempDir(), point))
		})
	}
}
