package terminal_test

import (
	"testing"
	"time"

	"github.com/stretchr/testify/assert"

	"github.com/char2cs/crowbar/api/internal/engine/workbench/terminal"
)

func TestDefaultLimits(t *testing.T) {
	assert.Equal(t, terminal.Limits{
		SoftPerOwner:    10,
		MaxSessions:     100,
		MaxModelBytes:   256 << 20,
		MaintenanceTick: 10 * time.Second,
	}, terminal.DefaultLimits())
}
