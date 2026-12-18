package bundle_test

import (
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/domain"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/model/fault"
)

func TestFile_Reads(t *testing.T) {
	stage, _ := newUnpacker(t, &fakeCompiler{})
	install(t, stage, "1.0.0")
	tests := []struct {
		name string
		file string
		want string
	}{
		{name: "listed file", file: indexFile, want: "<html>1.0.0</html>"},
		{name: "component", file: wasmFile, want: "wasm-1.0.0"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := stage.File("demo", tt.file)

			require.NoError(t, err)
			require.Equal(t, tt.want, string(got))
		})
	}
}

func TestFile_Refuses(t *testing.T) {
	stage, _ := newUnpacker(t, &fakeCompiler{})
	install(t, stage, "1.0.0")
	tests := []struct {
		name string
		id   domain.ExtensionID
		file string
		want error
	}{
		{name: "missing file", id: "demo", file: "tools/none.schema.json", want: fault.ErrNotFound},
		{name: "parent segment", id: "demo", file: "../x", want: fault.ErrInvalid},
		{name: "absolute", id: "demo", file: "/etc/passwd", want: fault.ErrInvalid},
		{name: "unknown extension", id: "absent", file: indexFile, want: fault.ErrNotFound},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, err := stage.File(tt.id, tt.file)

			require.ErrorIs(t, err, tt.want)
		})
	}
}

func TestManifest(t *testing.T) {
	stage, _ := newUnpacker(t, &fakeCompiler{})
	install(t, stage, "1.0.0")

	got, err := stage.Manifest("demo")

	require.NoError(t, err)
	require.Contains(t, string(got), `"ID":"demo"`)
	_, err = stage.Manifest("absent")
	require.ErrorIs(t, err, fault.ErrNotFound)
}
