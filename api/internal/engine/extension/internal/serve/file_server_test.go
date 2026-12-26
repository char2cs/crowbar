package serve_test

import (
	"io"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/layout"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/model/fault"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/serve"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/unpack"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/version"
)

type fakeSpecs struct{}

func (fakeSpecs) Decode(
	manifest []byte,
) (
	unpack.Spec,
	error,
) {
	return unpack.Spec{Files: map[string]string{"ui/index.html": string(manifest), "demo.wasm": "w"}}, nil
}

func installed(
	t *testing.T,
	manifest string,
) serve.Files {
	t.Helper()
	home := t.TempDir()
	versions := version.New(home)
	files := map[string][]byte{
		layout.ManifestName: []byte(manifest),
		"ui/index.html":     []byte("<html>"),
		"ui/sub/a.js":       []byte("a"),
	}
	_, err := versions.Extraction.Extract("demo", "1.0.0", files)
	require.NoError(t, err)
	require.NoError(t, versions.Rotation.Activate("demo", "1.0.0"))
	return serve.New(home, fakeSpecs{})
}

func TestFilesOpen(t *testing.T) {
	files := installed(t, "author: Ada\n")
	tests := []struct {
		name    string
		rel     string
		want    string
		wantErr error
	}{
		{name: "an index", rel: "index.html", want: "<html>"},
		{name: "a nested file", rel: "sub/a.js", want: "a"},
		{name: "a missing file", rel: "gone.js", wantErr: fault.ErrNotFound},
		{name: "a directory", rel: "sub", wantErr: fault.ErrNotFound},
		{name: "an escaping path", rel: "../crowbar.extension.yaml", wantErr: fault.ErrInvalid},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			requireOpened(t, files, tt.rel, tt.want, tt.wantErr)
		})
	}
	_, err := files.Open("other", "index.html")
	require.ErrorIs(t, err, fault.ErrNotFound)
}

func TestFilesUIDigest(t *testing.T) {
	files := installed(t, "author: Ada\n")

	digest, err := files.UIDigest("demo")

	require.NoError(t, err)
	assert.Equal(t, map[string]string{"ui/index.html": "author: Ada\n"}, digest)
	_, err = files.UIDigest("other")
	require.ErrorIs(t, err, fault.ErrNotFound)
}

func TestFilesAuthor(t *testing.T) {
	tests := []struct {
		name     string
		manifest string
		want     string
		wantErr  error
	}{
		{name: "a declared author", manifest: "author: Ada\n", want: "Ada"},
		{name: "no author", manifest: "name: x\n"},
		{name: "a malformed manifest", manifest: "author: [", wantErr: fault.ErrInvalid},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := installed(t, tt.manifest).Author("demo")

			require.ErrorIs(t, err, tt.wantErr)
			assert.Equal(t, tt.want, got)
		})
	}
	author, err := installed(t, "author: Ada\n").Author("other")
	require.NoError(t, err)
	assert.Empty(t, author)
}

func requireOpened(
	t *testing.T,
	files serve.Files,
	rel string,
	want string,
	wantErr error,
) {
	t.Helper()
	file, err := files.Open("demo", rel)
	require.ErrorIs(t, err, wantErr)
	if wantErr != nil {
		return
	}
	defer func() { require.NoError(t, file.Close()) }()
	got, err := io.ReadAll(file)
	require.NoError(t, err)
	assert.Equal(t, want, string(got))
}
