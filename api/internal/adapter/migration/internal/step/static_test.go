package step

import (
	"context"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/core/migrate"
)

func TestStaticPlan(t *testing.T) {
	fixed := migrate.Plan{}

	plan, err := Static(fixed)(context.Background(), migrate.Env{})

	require.NoError(t, err)
	assert.Equal(t, fixed, plan)
}
