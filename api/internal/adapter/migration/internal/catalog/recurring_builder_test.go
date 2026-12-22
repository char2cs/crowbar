package catalog

import (
	"testing"

	"github.com/stretchr/testify/assert"

	migratestep "github.com/char2cs/crowbar/api/internal/core/migrate/step"
)

func TestRecurring(t *testing.T) {
	assert.True(t, Recurring(migratestep.Step{}).Recurs)
}
