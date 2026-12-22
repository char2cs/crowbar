package step

import (
	"context"
	"testing"

	migratechange "github.com/char2cs/crowbar/api/internal/core/migrate/change"
	migratestep "github.com/char2cs/crowbar/api/internal/core/migrate/step"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestStaticPlan(t *testing.T) {
	fixed := migratechange.Plan{}

	plan, err := Static(fixed)(context.Background(), migratestep.Env{})

	require.NoError(t, err)
	assert.Equal(t, fixed, plan)
}
