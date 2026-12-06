package partition

import (
	"testing"
	"time"

	"github.com/stretchr/testify/require"
)

func TestRetryDelays(t *testing.T) {
	require.Equal(
		t,
		[]time.Duration{time.Second, 5 * time.Second, 30 * time.Second, 5 * time.Minute},
		retryDelays(),
	)
}
