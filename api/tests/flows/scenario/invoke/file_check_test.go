package invoke_test

import (
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/tests/flows/scenario/invoke"
	"github.com/char2cs/crowbar/api/tests/flows/scenario/kind"
)

func TestFileCheckValidate(t *testing.T) {
	tests := []struct {
		name    string
		check   invoke.FileCheck
		wantErr error
	}{
		{name: "path", check: invoke.FileCheck{Path: "README.md", Contains: "hi"}},
		{name: "no path", check: invoke.FileCheck{Contains: "hi"}, wantErr: kind.ErrMissingField},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			require.ErrorIs(t, tc.check.Validate(), tc.wantErr)
		})
	}
}
