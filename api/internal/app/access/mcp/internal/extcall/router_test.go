package extcall_test

import (
	"context"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/app/access/mcp/internal/extcall"
	"github.com/char2cs/crowbar/api/internal/app/access/mcp/internal/frame"
	"github.com/char2cs/crowbar/api/internal/domain/extension"
)

type standing struct{ held extcall.Standing }

func (s standing) Standing(
	context.Context,
	extension.ID,
) (
	extcall.Standing,
	error,
) {
	return s.held, nil
}

func TestInstructions(t *testing.T) {
	tools := extcall.New(standing{held: extcall.Standing{Description: "Branches"}}, nil, nil, nil)
	tests := []struct {
		server string
		want   string
	}{
		{server: "crw", want: ""},
		{server: "crw_git", want: "Branches"},
	}
	for _, tc := range tests {
		t.Run(tc.server, func(t *testing.T) {
			got, err := tools.Instructions(t.Context(), tc.server)

			require.NoError(t, err)
			assert.Equal(t, tc.want, got)
		})
	}
}

func TestCall_AnExtensionThatIsOffIsRefused(t *testing.T) {
	tools := extcall.New(standing{held: extcall.Standing{Name: "Git"}}, nil, nil, nil)

	_, _, err := tools.Call(t.Context(), frame.Call{Server: "crw_git"}, "branch_out", nil)

	require.EqualError(t, err, "Git is off")
}
