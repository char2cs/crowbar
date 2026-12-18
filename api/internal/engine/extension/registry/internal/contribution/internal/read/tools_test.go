package read_test

import (
	"os"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/bundle"
	"github.com/char2cs/crowbar/api/internal/engine/extension/registry/internal/contribution/internal/read"
)

func TestReadLoadsEachToolSchemaFromThePackage(t *testing.T) {
	raw, err := os.ReadFile(fixture)
	require.NoError(t, err)
	reader := read.NewReader(pack{manifest: raw, files: map[string][]byte{"tools/branch_out.schema.json": []byte("{}")}})

	offer, _, _, err := reader.Read(bundle.Unpacked{ID: gitID})

	require.NoError(t, err)
	assert.Equal(t, "branch_out", offer.Tools[0].Name)
	assert.Equal(t, []byte("{}"), offer.Tools[0].Schema)
}

func TestReadRefusesAMissingToolSchema(t *testing.T) {
	raw, err := os.ReadFile(fixture)
	require.NoError(t, err)

	_, _, _, err = read.NewReader(pack{manifest: raw, missing: "tools/branch_out.schema.json"}).Read(bundle.Unpacked{ID: gitID})

	require.ErrorIs(t, err, errMissing)
}
