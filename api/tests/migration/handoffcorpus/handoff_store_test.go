package handoffcorpus_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/tests/migration/handoffcorpus"
)

func TestHandoffStore_RefusesTheKeyItWasToldTo(t *testing.T) {
	got := handoffcorpus.RunHandoff(t, handoffcorpus.HandoffCase{FailOn: "k"}, echo)

	require.ErrorIs(t, got.Err, handoffcorpus.ErrPut)
	assert.Error(t, got.Err)
}
