package seed_test

import (
	"archive/zip"
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/bundle"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/layout"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/seed"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/unpack"
	"github.com/char2cs/crowbar/api/internal/engine/extension/runtime/loader"
)

type fakeInstaller struct {
	received []byte
	result   unpack.Result
	failure  error
}

func (f *fakeInstaller) Install(
	_ context.Context,
	pkg []byte,
) (
	unpack.Result,
	error,
) {
	f.received = pkg
	return f.result, f.failure
}

type fakeEnroller struct {
	enrolled []unpack.Result
	failure  error
}

func (f *fakeEnroller) Enroll(
	_ context.Context,
	unpacked unpack.Result,
) error {
	f.enrolled = append(f.enrolled, unpacked)
	return f.failure
}

type testSeedCase struct {
	name         string
	pkg          []byte
	installer    *fakeInstaller
	enroller     *fakeEnroller
	wantErr      error
	wantPackage  []byte
	wantEnrolled int
}

func TestSeed(t *testing.T) {
	errInstall := errors.New("install failed")
	errEnroll := errors.New("enroll failed")
	tests := []testSeedCase{
		{name: "no bundled package", installer: &fakeInstaller{}, enroller: &fakeEnroller{}},
		{
			name:         "installed and enrolled",
			pkg:          []byte("zip"),
			installer:    &fakeInstaller{result: unpack.Result{ID: "git"}},
			enroller:     &fakeEnroller{},
			wantPackage:  []byte("zip"),
			wantEnrolled: 1,
		},
		{
			name:        "install failure",
			pkg:         []byte("zip"),
			installer:   &fakeInstaller{failure: errInstall},
			enroller:    &fakeEnroller{},
			wantErr:     errInstall,
			wantPackage: []byte("zip"),
		},
		{
			name:         "enroll failure",
			pkg:          []byte("zip"),
			installer:    &fakeInstaller{result: unpack.Result{ID: "git"}},
			enroller:     &fakeEnroller{failure: errEnroll},
			wantErr:      errEnroll,
			wantPackage:  []byte("zip"),
			wantEnrolled: 1,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, tt.run)
	}
}

func (tt testSeedCase) run(
	t *testing.T,
) {
	err := seed.Seed(t.Context(), tt.installer, tt.enroller, tt.pkg)

	require.ErrorIs(t, err, tt.wantErr)
	assert.Len(t, tt.enroller.enrolled, tt.wantEnrolled)
	assert.Equal(t, tt.wantPackage, tt.installer.received)
}

type fakeSpecs struct{}

func (fakeSpecs) Decode(
	manifest []byte,
) (
	spec unpack.Spec,
	err error,
) {
	err = json.Unmarshal(manifest, &spec)
	return spec, err
}

type fakeCompiler struct{}

func (fakeCompiler) Compile(
	context.Context,
	[]byte,
) (
	loader.Module,
	error,
) {
	return idleModule{}, nil
}

type idleModule struct{ loader.Module }

func (idleModule) Close(
	_ context.Context,
) error {
	return nil
}

func gitPackage(
	t *testing.T,
) []byte {
	t.Helper()
	wasm := []byte("wasm")
	sum := sha256.Sum256(wasm)
	manifest, err := json.Marshal(unpack.Spec{
		ID:      "git",
		Version: "1.0.0",
		Wasm:    "extension.wasm",
		Files:   map[string]string{"extension.wasm": hex.EncodeToString(sum[:])},
	})
	require.NoError(t, err)
	var buffer bytes.Buffer
	writer := zip.NewWriter(&buffer)
	for name, content := range map[string][]byte{layout.ManifestName: manifest, "extension.wasm": wasm} {
		member, err := writer.Create(name)
		require.NoError(t, err)
		_, err = member.Write(content)
		require.NoError(t, err)
	}
	require.NoError(t, writer.Close())
	return buffer.Bytes()
}

func TestSeed_WritesNothingUnderIncoming(t *testing.T) {
	home := t.TempDir()
	installer := bundle.NewBundledUnpacker(home, fakeSpecs{}, fakeCompiler{})

	require.NoError(t, seed.Seed(t.Context(), installer, &fakeEnroller{}, gitPackage(t)))

	assert.FileExists(t, filepath.Join(home, "git", "1.0.0", "extension.wasm"))
	assert.NoDirExists(t, filepath.Join(home, layout.IncomingDir))
}
