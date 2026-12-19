package ceiling

import (
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
)

func TestDefaultLimits(t *testing.T) {
	assert.Equal(t, Limits{
		SoftPerOwner:    10,
		MaxSessions:     100,
		MaxModelBytes:   256 << 20,
		MaintenanceTick: 10 * time.Second,
	}, DefaultLimits())
}
