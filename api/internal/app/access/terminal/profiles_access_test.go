package terminal_test

import (
	"context"
	"errors"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	accessterminal "github.com/char2cs/crowbar/api/internal/app/access/terminal"
	workbench "github.com/char2cs/crowbar/api/internal/engine/workbench/terminal"
)

var errStore = errors.New("store failed")

type fakeProfileLister struct {
	profiles []workbench.Profile
	err      error
}

func (l fakeProfileLister) ListProfiles(
	_ context.Context,
) (
	[]workbench.Profile,
	error,
) {
	return l.profiles, l.err
}

func TestProfiles_List(t *testing.T) {
	stored := []workbench.Profile{{ID: "p1", Name: "zsh"}}
	tests := []struct {
		name    string
		lister  fakeProfileLister
		want    []workbench.Profile
		wantErr error
	}{
		{name: "passes the engine's profiles through", lister: fakeProfileLister{profiles: stored}, want: stored},
		{name: "store failure is returned", lister: fakeProfileLister{err: errStore}, wantErr: errStore},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := accessterminal.NewProfiles(tt.lister).List(context.Background())

			require.ErrorIs(t, err, tt.wantErr)
			assert.Equal(t, tt.want, got)
		})
	}
}
