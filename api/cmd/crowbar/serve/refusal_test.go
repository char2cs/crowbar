package serve

import (
	"errors"
	"fmt"
	"io/fs"
	"syscall"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/core/gateway"
)

func TestExplain(t *testing.T) {
	other := errors.New("boom")
	tests := []struct {
		name  string
		cause error
		said  string
	}{
		{"a second engine on one home", gateway.ErrDaemonRunning, saidRunning},
		{"a home without write permission", fs.ErrPermission, saidReadOnly},
		{"a home on a read only disk", syscall.EROFS, saidReadOnly},
		{"anything else", other, "internal: gateway: boom"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := explain(fmt.Errorf("internal: gateway: %w", tt.cause))

			require.ErrorIs(t, err, tt.cause)
			assert.Equal(t, tt.said, err.Error())
		})
	}
}
