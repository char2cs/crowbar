package destination

import (
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
)

func TestFixedClock_NowIsAlwaysTheSameInstant(t *testing.T) {
	at := time.Date(2026, time.December, 8, 9, 0, 0, 0, time.UTC)
	clock := FixedClock{At: at}

	assert.Equal(t, at, clock.Now())
	assert.Equal(t, at, clock.Now())
}
