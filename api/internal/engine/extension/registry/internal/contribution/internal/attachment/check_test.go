package attachment_test

import (
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/engine/extension/registry/internal/contribution/internal/attachment"
	"github.com/char2cs/crowbar/api/internal/engine/extension/registry/internal/contribution/internal/check"
)

type testCheckOpensCase struct {
	name        string
	attachments []attachment.Type
	bad         bool
}

func TestCheckOpens(t *testing.T) {
	tests := []testCheckOpensCase{
		{"declared open", []attachment.Type{{ID: "pr", Open: "a.open"}}, false},
		{"no open", []attachment.Type{{ID: "pr"}}, false},
		{"missing id", []attachment.Type{{Open: "a.open"}}, true},
		{"undeclared open", []attachment.Type{{ID: "pr", Open: "a.other"}}, true},
	}
	for _, tt := range tests {
		t.Run(tt.name, tt.run)
	}
}

func (tt testCheckOpensCase) run(
	t *testing.T,
) {
	err := attachment.CheckOpens(tt.attachments, []string{"a.open"})

	if tt.bad {
		require.ErrorIs(t, err, check.ErrRejected)
		return
	}
	require.NoError(t, err)
}
