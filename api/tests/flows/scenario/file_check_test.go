package scenario_test

import (
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/tests/flows/scenario"
)

func TestFileCheckValidate(t *testing.T) {
	tests := []struct {
		name    string
		check   scenario.FileCheck
		wantErr error
	}{
		{name: "path", check: scenario.FileCheck{Path: "README.md", Contains: "hi"}},
		{name: "no path", check: scenario.FileCheck{Contains: "hi"}, wantErr: scenario.ErrMissingField},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			require.ErrorIs(t, tc.check.Validate(), tc.wantErr)
		})
	}
}
