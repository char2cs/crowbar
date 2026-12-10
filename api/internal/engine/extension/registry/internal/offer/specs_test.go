package offer_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/bundle"
	"github.com/char2cs/crowbar/api/internal/engine/extension/registry/internal/offer"
)

func TestSpecs_DecodeDelegates(t *testing.T) {
	want := bundle.UnpackSpec{ID: "x"}
	specs := offer.Specs(func(
		[]byte,
	) (
		bundle.UnpackSpec,
		error,
	) {
		return want, nil
	})

	got, err := specs.Decode(nil)

	require.NoError(t, err)
	assert.Equal(t, want, got)
}
