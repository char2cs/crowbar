package bundle_test

import (
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/model"
)

func TestUnpacker_Wasm(t *testing.T) {
	stage, _ := newUnpacker(t, &fakeCompiler{})
	install(t, stage, "2.0.0")

	got, err := stage.Wasm("demo")
	require.NoError(t, err)
	require.Equal(t, "wasm-2.0.0", string(got))

	_, err = stage.Wasm("absent")
	require.ErrorIs(t, err, model.ErrNotFound)
}
