package alarm_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/alarm"
)

func TestNew_WhatIsSetIsKeptForItsExtension(t *testing.T) {
	given := newWorld(t)
	given.clock.set(1)
	setter, kept, _ := given.build()

	require.NoError(t, setter.Set(t.Context(), demoID, "a", "s1", alarm.Moment{AtMs: 1}))

	errands, err := kept.Undelivered(t.Context(), demoID)
	require.NoError(t, err)
	assert.Len(t, errands, 1)
}
