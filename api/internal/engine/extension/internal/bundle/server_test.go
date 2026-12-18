package bundle_test

import (
	"io"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/bundle"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/model/fault"
)

func serving(
	t *testing.T,
	versions ...fixture,
) *bundle.Server {
	t.Helper()
	unpacker, home := newUnpacker(t, &fakeCompiler{})
	for _, held := range versions {
		install(t, unpacker, held.version)
	}
	return bundle.NewServer(home, fakeSpecs{})
}

func readAll(
	t *testing.T,
	server *bundle.Server,
	rel string,
) string {
	t.Helper()
	file, err := server.Open("demo", rel)
	require.NoError(t, err)
	got, err := io.ReadAll(file)
	require.NoError(t, err)
	require.NoError(t, file.Close())
	return string(got)
}

func TestServer_Open(t *testing.T) {
	server := serving(t, good("1.0.0"))
	tests := []struct {
		name string
		rel  string
		want string
	}{
		{name: "entry file", rel: "index.html", want: "<html>1.0.0</html>"},
		{name: "nested file", rel: "assets/app.js", want: "console.log(1)"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			require.Equal(t, tt.want, readAll(t, server, tt.rel))
		})
	}
}

func TestServer_OpenRefusals(t *testing.T) {
	server := serving(t, good("1.0.0"))
	tests := []struct {
		name    string
		rel     string
		wantErr error
	}{
		{name: "traversal", rel: "../extension.wasm", wantErr: fault.ErrInvalid},
		{name: "deep traversal", rel: "assets/../../extension.wasm", wantErr: fault.ErrInvalid},
		{name: "absolute", rel: "/index.html", wantErr: fault.ErrInvalid},
		{name: "backslash", rel: `assets\app.js`, wantErr: fault.ErrInvalid},
		{name: "empty", rel: "", wantErr: fault.ErrInvalid},
		{name: "dot", rel: ".", wantErr: fault.ErrInvalid},
		{name: "missing", rel: "nope.html", wantErr: fault.ErrNotFound},
		{name: "directory", rel: "assets", wantErr: fault.ErrNotFound},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, err := server.Open("demo", tt.rel)

			require.ErrorIs(t, err, tt.wantErr)
		})
	}
}

func TestServer_OpenUnknownExtension(t *testing.T) {
	server := serving(t)

	_, err := server.Open("absent", "index.html")

	require.ErrorIs(t, err, fault.ErrNotFound)
}

func TestServer_OpenServesTheCurrentVersion(t *testing.T) {
	server := serving(t, good("1.0.0"), good("2.0.0"))

	require.Equal(t, "<html>2.0.0</html>", readAll(t, server, "index.html"))
}

func TestServer_OpenPackageWithoutUI(t *testing.T) {
	headless := good("1.0.0")
	headless.headless = true
	unpacker, home := newUnpacker(t, &fakeCompiler{})
	_, err := unpacker.Install(t.Context(), write(t, headless.build(t)))
	require.NoError(t, err)
	server := bundle.NewServer(home, fakeSpecs{})

	_, openErr := server.Open("demo", "index.html")
	digest, digestErr := server.UIDigest("demo")

	require.ErrorIs(t, openErr, fault.ErrNotFound)
	require.NoError(t, digestErr)
	require.Empty(t, digest)
}

func TestServer_UIDigest(t *testing.T) {
	server := serving(t, good("1.0.0"))

	digest, err := server.UIDigest("demo")

	require.NoError(t, err)
	require.Equal(t, map[string]string{
		indexFile: sum([]byte("<html>1.0.0</html>")),
		assetFile: sum([]byte("console.log(1)")),
	}, digest)
}

func TestServer_UIDigestUnknownExtension(t *testing.T) {
	server := serving(t)

	_, err := server.UIDigest("absent")

	require.ErrorIs(t, err, fault.ErrNotFound)
}
