package extension_test

import (
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/engine/extension"
)

func TestSpecDecoder(t *testing.T) {
	spec, err := extension.NewSpecDecoder().Decode(demoFiles()["crowbar.extension.yaml"])

	require.NoError(t, err)
	require.Equal(t, string(demoID), spec.ID)
	require.Equal(t, demoVersion, spec.Version)
	require.Equal(t, demoWasmName, spec.Wasm)
	require.Len(t, spec.Files, 3)
}

func TestSpecDecoder_RejectsTextThatIsNotAManifest(t *testing.T) {
	_, err := extension.NewSpecDecoder().Decode([]byte("not: [a manifest"))

	require.Error(t, err)
}
