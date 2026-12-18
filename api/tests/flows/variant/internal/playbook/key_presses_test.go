package playbook_test

import (
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/tests/flows/variant/internal/playbook"
)

func TestKeyPressesRepeatsTheKeyStep(t *testing.T) {
	tests := []struct {
		count int
		want  int
	}{{0, 0}, {1, 1}, {4, 4}}
	for _, tc := range tests {
		steps := playbook.KeyPresses(tc.count)
		require.Len(t, steps, tc.want)
		for _, step := range steps {
			require.Equal(t, "k", step.Key)
		}
	}
}
