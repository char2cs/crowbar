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

	domainbundle "github.com/char2cs/crowbar/api/internal/domain/extension/bundle"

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
	enrolled []domainbundle.Entry
	failure  error
}

func (f *fakeEnroller) Enroll(
	_ context.Context,
	_ unpack.Result,
	member domainbundle.Entry,
) error {
	f.enrolled = append(f.enrolled, member)
	return f.failure
}

type testSeedCase struct {
	name         string
	installer    *fakeInstaller
	enroller     *fakeEnroller
	wantErr      error
	wantEnrolled int
}

func TestSeed(t *testing.T) {
	errInstall := errors.New("install failed")
	errEnroll := errors.New("enroll failed")
	tests := []testSeedCase{
		{
			name:         "installed and enrolled",
			installer:    &fakeInstaller{result: unpack.Result{ID: "git"}},
			enroller:     &fakeEnroller{},
			wantEnrolled: 1,
		},
		{
			name:      "install failure",
			installer: &fakeInstaller{failure: errInstall},
			enroller:  &fakeEnroller{},
			wantErr:   errInstall,
		},
		{
			name:         "enroll failure",
			installer:    &fakeInstaller{result: unpack.Result{ID: "git"}},
			enroller:     &fakeEnroller{failure: errEnroll},
			wantErr:      errEnroll,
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
	member := domainbundle.Entry{ID: "git", Package: []byte("zip")}

	err := seed.Seed(t.Context(), tt.installer, tt.enroller, member)

	require.ErrorIs(t, err, tt.wantErr)
	assert.Len(t, tt.enroller.enrolled, tt.wantEnrolled)
	assert.Equal(t, member.Package, tt.installer.received)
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
	installer := bundle.NewBundledUnpacker(home, fakeSpecs{}, fakeCompiler{}, "git")

	require.NoError(t, seed.Seed(t.Context(), installer, &fakeEnroller{}, domainbundle.Entry{ID: "git", Package: gitPackage(t)}))

	assert.FileExists(t, filepath.Join(home, "git", "1.0.0", "extension.wasm"))
	assert.NoDirExists(t, filepath.Join(home, layout.IncomingDir))
}
