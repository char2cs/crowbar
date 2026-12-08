package bundle_test

import (
	"context"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/bundle"
)

func TestInstall_VerifyRefusals(t *testing.T) {
	tests := []struct {
		name    string
		fixture fixture
		wantKey string
	}{
		{name: "digest mismatch", fixture: fixture{id: "demo", version: "1.0.0", corrupt: map[string]string{indexFile: "tampered"}}, wantKey: indexFile},
		{name: "file missing from package", fixture: fixture{id: "demo", version: "1.0.0", omit: []string{assetFile}}, wantKey: assetFile},
		{name: "file extra to files", fixture: fixture{id: "demo", version: "1.0.0", extra: map[string]string{"stray.txt": "x"}}, wantKey: "stray.txt"},
		{name: "manifest missing", fixture: fixture{id: "demo", version: "1.0.0", omit: []string{manifestFile}}, wantKey: manifestFile},
		{name: "component missing", fixture: fixture{id: "demo", version: "1.0.0", omit: []string{wasmFile}}, wantKey: wasmFile},
		{name: "id not an extension id", fixture: fixture{id: "../evil", version: "1.0.0"}, wantKey: manifestFile},
		{name: "version with a separator", fixture: fixture{id: "demo", version: "1/0"}, wantKey: "demo"},
		{name: "hidden version", fixture: fixture{id: "demo", version: ".unpack-x"}, wantKey: "demo"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			compiler := &fakeCompiler{}
			unpacker, _ := newUnpacker(t, compiler)
			fix := tt.fixture
			fix.wasm = "wasm-"

			_, err := unpacker.Install(context.Background(), write(t, fix.build(t)))

			var bad bundle.UnpackRejected
			require.ErrorAs(t, err, &bad)
			require.Equal(t, tt.wantKey, bad.Key)
			require.Empty(t, compiler.seen)
		})
	}
}
