package step

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/char2cs/crowbar/api/internal/core/migrate"
)

func TestRecurring(t *testing.T) {
	assert.True(t, Recurring(migrate.Step{}).Recurs)
}
