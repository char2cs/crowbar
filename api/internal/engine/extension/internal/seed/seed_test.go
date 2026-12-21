package seed_test

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/layout"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/seed"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/unpack"
)

type fakeInstaller struct {
	staged  []byte
	path    string
	result  unpack.Result
	failure error
}

func (f *fakeInstaller) Install(
	_ context.Context,
	path string,
) (
	unpack.Result,
	error,
) {
	f.path = path
	f.staged, _ = os.ReadFile(path)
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
	wantStaged   bool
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
			wantStaged:   true,
			wantEnrolled: 1,
		},
		{
			name:       "install failure",
			pkg:        []byte("zip"),
			installer:  &fakeInstaller{failure: errInstall},
			enroller:   &fakeEnroller{},
			wantErr:    errInstall,
			wantStaged: true,
		},
		{
			name:         "enroll failure",
			pkg:          []byte("zip"),
			installer:    &fakeInstaller{result: unpack.Result{ID: "git"}},
			enroller:     &fakeEnroller{failure: errEnroll},
			wantErr:      errEnroll,
			wantStaged:   true,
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
	home := t.TempDir()

	err := seed.Seed(t.Context(), home, tt.installer, tt.enroller, tt.pkg)

	require.ErrorIs(t, err, tt.wantErr)
	assert.Len(t, tt.enroller.enrolled, tt.wantEnrolled)
	if !tt.wantStaged {
		assert.Empty(t, tt.installer.path)
		return
	}
	assert.Equal(t, tt.pkg, tt.installer.staged)
	assert.Equal(t, filepath.Join(home, layout.IncomingDir), filepath.Dir(tt.installer.path))
	assert.NoFileExists(t, tt.installer.path)
}
