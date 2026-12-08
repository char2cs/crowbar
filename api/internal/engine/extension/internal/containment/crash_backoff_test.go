package containment

import (
	"testing"
	"time"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/model"
)

func TestBackoffFor(t *testing.T) {
	tests := []struct {
		crashes int
		want    time.Duration
	}{
		{crashes: 1, want: model.CrashBackoffFirst},
		{crashes: 2, want: model.CrashBackoffSecond},
		{crashes: 3, want: model.CrashBackoffThird},
		{crashes: 9, want: model.CrashBackoffThird},
	}
	for _, tt := range tests {
		require.Equal(t, tt.want, backoffFor(tt.crashes))
	}
}
