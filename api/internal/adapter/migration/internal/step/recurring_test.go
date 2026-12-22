package step

import (
	"testing"

	migratestep "github.com/char2cs/crowbar/api/internal/core/migrate/step"

	"github.com/stretchr/testify/assert"
)

func TestRecurring(t *testing.T) {
	assert.True(t, Recurring(migratestep.Step{}).Recurs)
}
