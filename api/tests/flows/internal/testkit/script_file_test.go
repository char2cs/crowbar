package testkit_test

import (
	"os"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/tests/flows/internal/testkit"
)

func TestScriptFile(t *testing.T) {
	tests := []struct {
		name string
		body string
	}{
		{name: "empty", body: ""},
		{name: "steps", body: "steps: []\n"},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			read, err := os.ReadFile(testkit.ScriptFile(t, tc.body))
			require.NoError(t, err)
			require.Equal(t, tc.body, string(read))
		})
	}
}
