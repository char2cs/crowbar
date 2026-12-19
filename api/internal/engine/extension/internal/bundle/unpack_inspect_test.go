package bundle_test

import (
	"context"
	"testing"

	"github.com/char2cs/crowbar/api/internal/domain/extension"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/bundle"
)

func TestInspectReadsTheIdentityWithoutUnpacking(t *testing.T) {
	data := good("1.2.0").build(t)
	compiler := &fakeCompiler{}
	unpacker, home := newUnpacker(t, compiler)

	got, err := unpacker.Inspect(t.Context(), write(t, data))

	require.NoError(t, err)
	require.Equal(t, bundle.Unpacked{ID: extension.ID("demo"), Version: "1.2.0", Digest: sum(data)}, got)
	require.Empty(t, compiler.seen)
	require.NoDirExists(t, home+"/demo")
}

func TestInspectRefusesWhatInstallRefuses(t *testing.T) {
	tests := []struct {
		name string
		data []byte
	}{
		{name: "not an archive", data: []byte("nope")},
		{name: "a file with the wrong digest", data: fixture{id: "demo", version: "1.0.0", wasm: "wasm-", corrupt: map[string]string{wasmFile: "tampered"}}.build(t)},
		{name: "the reserved id", data: fixture{id: "git", version: "1.0.0", wasm: "wasm-"}.build(t)},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			unpacker, _ := newUnpacker(t, &fakeCompiler{})

			_, err := unpacker.Inspect(t.Context(), write(t, tc.data))

			require.Error(t, err)
		})
	}
}

func TestInspectHonoursACancelledContext(t *testing.T) {
	ctx, cancel := context.WithCancel(t.Context())
	cancel()
	unpacker, _ := newUnpacker(t, &fakeCompiler{})

	_, err := unpacker.Inspect(ctx, write(t, good("1.0.0").build(t)))

	require.ErrorIs(t, err, context.Canceled)
}
