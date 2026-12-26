package read_test

import (
	"os"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/unpack"
	"github.com/char2cs/crowbar/api/internal/engine/extension/registry/internal/contribution/internal/read"
)

func TestReadLoadsEachEmittedEventSchema(t *testing.T) {
	raw, err := os.ReadFile(fixture)
	require.NoError(t, err)
	reader := read.NewLoader(pack{manifest: raw, files: map[string][]byte{"events/review-changed.schema.json": []byte("{}")}})

	offer, _, _, err := reader.Read(unpack.Result{ID: gitID})

	require.NoError(t, err)
	require.Len(t, offer.Emits, 1)
	assert.Equal(t, "git.review-changed", offer.Emits[0].Name)
	assert.JSONEq(t, "{}", string(offer.Emits[0].Schema))
}

func TestReadRefusesAMissingEventSchema(t *testing.T) {
	raw, err := os.ReadFile(fixture)
	require.NoError(t, err)

	_, _, _, err = read.NewLoader(pack{manifest: raw, missing: "events/review-changed.schema.json"}).Read(unpack.Result{ID: gitID})

	require.ErrorIs(t, err, errMissing)
}

func TestReadLoadsEachToolSchemaFromThePackage(t *testing.T) {
	raw, err := os.ReadFile(fixture)
	require.NoError(t, err)
	reader := read.NewLoader(pack{manifest: raw, files: map[string][]byte{"tools/branch_out.schema.json": []byte("{}")}})

	offer, _, _, err := reader.Read(unpack.Result{ID: gitID})

	require.NoError(t, err)
	assert.Equal(t, "branch_out", offer.Tools[0].Name)
	assert.Equal(t, []byte("{}"), offer.Tools[0].Schema)
}

func TestReadRefusesAMissingToolSchema(t *testing.T) {
	raw, err := os.ReadFile(fixture)
	require.NoError(t, err)

	_, _, _, err = read.NewLoader(pack{manifest: raw, missing: "tools/branch_out.schema.json"}).Read(unpack.Result{ID: gitID})

	require.ErrorIs(t, err, errMissing)
}
