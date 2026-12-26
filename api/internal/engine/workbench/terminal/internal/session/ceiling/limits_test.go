package ceiling

import (
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
)

func TestDefaultLimits(t *testing.T) {
	tests := []struct {
		name string
		want Limits
	}{
		{
			name: "documented defaults",
			want: Limits{
				SoftPerOwner:    10,
				MaxSessions:     100,
				MaxModelBytes:   256 << 20,
				MaintenanceTick: 10 * time.Second,
			},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) { assert.Equal(t, tt.want, DefaultLimits()) })
	}
}
