package running_test

import (
	"context"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestNew_AServedCallRunsUnderTheGuard(t *testing.T) {
	given := newWorld(t)
	instances, _ := given.build()

	_, err := serve(t, instances)

	require.NoError(t, err)
	assert.Equal(t, []string{"enter demo", "leave demo"}, given.inflight.events)
}

func silentCall(
	context.Context,
) (
	[]any,
	error,
) {
	return nil, nil
}
