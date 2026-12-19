package read_test

import (
	"os"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/bundle"
	"github.com/char2cs/crowbar/api/internal/engine/extension/registry/internal/contribution/internal/read"
)

func TestReadLoadsEachEmittedEventSchema(t *testing.T) {
	raw, err := os.ReadFile(fixture)
	require.NoError(t, err)
	reader := read.NewReader(pack{manifest: raw, files: map[string][]byte{"events/review-changed.schema.json": []byte("{}")}})

	offer, _, _, err := reader.Read(bundle.Unpacked{ID: gitID})

	require.NoError(t, err)
	require.Len(t, offer.Emits, 1)
	assert.Equal(t, "git.review-changed", offer.Emits[0].Name)
	assert.JSONEq(t, "{}", string(offer.Emits[0].Schema))
}

func TestReadRefusesAMissingEventSchema(t *testing.T) {
	raw, err := os.ReadFile(fixture)
	require.NoError(t, err)

	_, _, _, err = read.NewReader(pack{manifest: raw, missing: "events/review-changed.schema.json"}).Read(bundle.Unpacked{ID: gitID})

	require.ErrorIs(t, err, errMissing)
}
