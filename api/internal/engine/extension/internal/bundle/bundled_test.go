package bundle_test

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/bundle"
)

var errEnroll = errors.New("enroll failed")

type fakeEnroller struct {
	err  error
	seen []bundle.Unpacked
}

func (e *fakeEnroller) Enroll(
	_ context.Context,
	unpacked bundle.Unpacked,
) error {
	e.seen = append(e.seen, unpacked)
	return e.err
}

func bundledPackage(
	t *testing.T,
	id string,
	version string,
) []byte {
	t.Helper()
	return fixture{id: id, version: version, wasm: "wasm-"}.build(t)
}

type seedCase struct {
	name     string
	id       string
	empty    bool
	enroll   error
	compile  error
	wantErr  error
	wantAs   any
	enrolled int
}

func TestSeed(t *testing.T) {
	tests := []seedCase{
		{name: "no embedded package does nothing", empty: true},
		{name: "installs the package and enrolls it", id: "git", enrolled: 1},
		{name: "refuses a package with another id", id: "demo", wantAs: &bundle.UnpackRejected{}},
		{name: "reports an enroll failure", id: "git", enroll: errEnroll, wantErr: errEnroll, enrolled: 1},
		{name: "reports a compile failure and enrolls nothing", id: "git", compile: os.ErrInvalid, wantAs: &bundle.UnpackRejected{}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			runSeed(t, tt)
		})
	}
}

func runSeed(
	t *testing.T,
	tt seedCase,
) {
	t.Helper()
	var pkg []byte
	if !tt.empty {
		pkg = bundledPackage(t, tt.id, "1.0.0")
	}
	unpacker, home := newBundledUnpacker(t, &fakeCompiler{err: tt.compile})
	enroller := &fakeEnroller{err: tt.enroll}
	err := bundle.Seed(context.Background(), home, unpacker, enroller, pkg)
	requireOutcome(t, err, tt.wantErr, tt.wantAs)
	require.Len(t, enroller.seen, tt.enrolled)
	requireNoStaged(t, home)
}

func newBundledUnpacker(
	t *testing.T,
	compiler *fakeCompiler,
) (
	unpacker *bundle.Unpacker,
	home string,
) {
	t.Helper()
	home = t.TempDir()
	return bundle.NewBundledUnpacker(home, fakeSpecs{}, compiler), home
}

func requireOutcome(
	t *testing.T,
	err error,
	wantErr error,
	wantAs any,
) {
	t.Helper()
	switch {
	case wantErr != nil:
		require.ErrorIs(t, err, wantErr)
	case wantAs != nil:
		require.ErrorAs(t, err, wantAs)
	default:
		require.NoError(t, err)
	}
}

func TestSeed_Versions(t *testing.T) {
	tests := []struct {
		name     string
		versions []string
		want     string
	}{
		{name: "same version twice keeps it", versions: []string{"1.0.0", "1.0.0"}, want: "1.0.0"},
		{name: "a newer binary moves forward", versions: []string{"1.0.0", "1.1.0"}, want: "1.1.0"},
		{name: "an older binary runs its own git", versions: []string{"1.1.0", "1.0.0"}, want: "1.0.0"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			runVersions(t, tt.versions, tt.want)
		})
	}
}

func runVersions(
	t *testing.T,
	versions []string,
	want string,
) {
	t.Helper()
	unpacker, home := newBundledUnpacker(t, &fakeCompiler{})
	enroller := &fakeEnroller{}
	for _, version := range versions {
		pkg := bundledPackage(t, "git", version)
		require.NoError(t, bundle.Seed(context.Background(), home, unpacker, enroller, pkg))
	}
	current, err := unpacker.Current("git")
	require.NoError(t, err)
	require.Equal(t, want, current)
	require.Len(t, enroller.seen, len(versions))
	require.Equal(t, want, enroller.seen[len(versions)-1].Version)
}

func requireNoStaged(
	t *testing.T,
	home string,
) {
	t.Helper()
	entries, err := os.ReadDir(filepath.Join(home, "incoming"))
	if errors.Is(err, os.ErrNotExist) {
		return
	}
	require.NoError(t, err)
	require.Empty(t, entries)
}
