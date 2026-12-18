package attachment_test

import (
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/engine/extension/registry/internal/contribution/internal/attachment"
	"github.com/char2cs/crowbar/api/internal/engine/extension/registry/internal/contribution/internal/check"
)

func TestCheckOpens(t *testing.T) {
	tests := []struct {
		name        string
		attachments []attachment.AttachmentType
		bad         bool
	}{
		{"declared open", []attachment.AttachmentType{{ID: "pr", Open: "a.open"}}, false},
		{"no open", []attachment.AttachmentType{{ID: "pr"}}, false},
		{"missing id", []attachment.AttachmentType{{Open: "a.open"}}, true},
		{"undeclared open", []attachment.AttachmentType{{ID: "pr", Open: "a.other"}}, true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := attachment.CheckOpens(tt.attachments, []string{"a.open"})

			if tt.bad {
				require.ErrorIs(t, err, check.ErrRejected)
				return
			}
			require.NoError(t, err)
		})
	}
}
