package constraint_test

import (
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/model/verdict"
)

func TestRuleRefusal(t *testing.T) {
	tests := []struct {
		name      string
		extension string
		want      string
	}{
		{name: "names the extension", extension: "Git", want: "refused: Git: Read-only: this branch is locked"},
		{name: "names another extension", extension: "Notes", want: "refused: Notes: Read-only: this branch is locked"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := lockDeny().Refusal(tt.extension)

			require.ErrorIs(t, err, verdict.ErrRefused)
			require.EqualError(t, err, tt.want)
		})
	}
}
