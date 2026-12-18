package touch_test

import (
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/tests/flows/scenario/script"
	"github.com/char2cs/crowbar/api/tests/flows/variant/desk"
	"github.com/char2cs/crowbar/api/tests/flows/variant/internal/double"
)

func TestKeysWithoutAShellReportErrNoShell(t *testing.T) {
	tests := []struct {
		name string
		step script.Step
	}{
		{name: "key", step: script.Step{Key: "mod+n"}},
		{name: "type", step: script.Step{Type: "hello"}},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			require.ErrorIs(t, double.RunWithoutShell(t, tc.step), desk.ErrNoShell)
		})
	}
}
