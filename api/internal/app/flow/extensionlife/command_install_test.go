package extensionlife_test

import (
	"context"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestInstallReturnsTheRecord(t *testing.T) {
	t.Parallel()
	setup := newRig()

	got, err := setup.life().Install(context.Background(), "a.crowbar-ext")

	require.NoError(t, err)
	assert.Same(t, setup.packages.record, got)
	assert.Equal(t, []string{"install a.crowbar-ext", "cancel flow"}, setup.journal.steps)
}

func TestInstallWrapsTheEngineFailure(t *testing.T) {
	t.Parallel()
	setup := newRig()
	setup.packages.fail = errBoom

	got, err := setup.life().Install(context.Background(), "a.crowbar-ext")

	require.ErrorIs(t, err, errBoom)
	assert.Nil(t, got)
	assert.Equal(t, []string{"install a.crowbar-ext"}, setup.journal.steps)
}

func TestInstallReportsACancelFailure(t *testing.T) {
	t.Parallel()
	setup := newRig()
	setup.cancel.fail = errBoom

	got, err := setup.life().Install(context.Background(), "a.crowbar-ext")

	require.ErrorIs(t, err, errBoom)
	assert.Same(t, setup.packages.record, got)
}
