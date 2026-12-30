package update_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/domain/extension"
)

type installCase struct {
	name     string
	refused  error
	records  []string
	offered  string
	want     extension.InstallResult
	wantErr  error
	observed []string
}

func (tt installCase) check(t *testing.T) {
	given := newWorld(t)
	given.staging.offered, given.staging.err = tt.offered, tt.refused
	given.installAll(t, tt.records)
	intake, _ := given.build()

	installed, result, err := intake.Install(t.Context(), "demo.crowbar-ext")

	require.ErrorIs(t, err, tt.wantErr)
	assert.Equal(t, tt.want, result)
	assert.Equal(t, tt.observed, given.steps)
	assert.Equal(t, tt.wantErr == nil, installed != nil)
}

func (w *world) installAll(
	t *testing.T,
	versions []string,
) {
	t.Helper()
	for _, version := range versions {
		w.install(t, version)
	}
}

func TestInstaller_Install(t *testing.T) {
	tests := []installCase{
		{name: "a refused package installs nothing", refused: errBroken, offered: "1.0.0", wantErr: errBroken},
		{name: "a new extension is activated and announced", offered: "1.0.0", want: extension.Installed, observed: []string{"activate 1.0.0", "announce demo"}},
		{name: "the same package again changes nothing", records: []string{"1.0.0"}, offered: "1.0.0", want: extension.AlreadyInstalled},
		{
			name: "a newer package is applied and the extension woken", records: []string{"1.0.0"}, offered: "1.1.0", want: extension.Updated,
			observed: []string{"suspend demo", "drain demo", "activate 1.1.0", "upgrade", "retire", "settle demo", "refresh demo", "clear demo", "start demo", "resume demo", "reactivate demo"},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, tt.check)
	}
}
