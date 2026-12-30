package deadline_test

import (
	"testing"
	"time"

	"github.com/stretchr/testify/assert"

	"github.com/char2cs/crowbar/api/internal/engine/extension/runtime/budget/deadline"
)

func TestWith_AContextCarriesItsCallsDeadline(t *testing.T) {
	at := time.Unix(60, 0)

	got, found := deadline.From(deadline.With(t.Context(), at))

	assert.True(t, found)
	assert.Equal(t, at, got)
}

func TestFrom_AContextWithoutADeadlineCarriesNone(t *testing.T) {
	_, found := deadline.From(t.Context())

	assert.False(t, found)
}
