package announce_test

import (
	"context"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/domain/extension"
	"github.com/char2cs/crowbar/api/internal/domain/folder"
	"github.com/char2cs/crowbar/api/internal/domain/space"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/announce"
	portfolder "github.com/char2cs/crowbar/api/internal/engine/extension/port/folder"
	portspace "github.com/char2cs/crowbar/api/internal/engine/extension/port/space"
)

type spaces struct {
	portspace.Reader
	err error
}

func (s spaces) List(
	context.Context,
) (
	[]space.Space,
	error,
) {
	return []space.Space{{ID: "bare"}, {ID: "rowed"}}, s.err
}

type folders struct {
	portfolder.Lister
	err error
}

func (f folders) List(
	_ context.Context,
	_ extension.ID,
	spaceID string,
) (
	[]folder.Folder,
	error,
) {
	if spaceID != "rowed" {
		return nil, f.err
	}
	return []folder.Folder{{ID: "f1"}}, nil
}

func TestRows(t *testing.T) {
	tests := []struct {
		name    string
		spaces  error
		folders error
		want    []string
		wantErr error
	}{
		{name: "only the spaces with rows are held", want: []string{"rowed"}},
		{name: "unreadable spaces are reported", spaces: errBroken, wantErr: errBroken},
		{name: "an unreadable space does not hide the others", folders: errBroken, want: []string{"rowed"}, wantErr: errBroken},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			rows := announce.NewRows(spaces{err: tt.spaces}, folders{err: tt.folders})

			got, err := rows.Spaces(t.Context(), demoID)

			require.ErrorIs(t, err, tt.wantErr)
			assert.Equal(t, tt.want, got)
		})
	}
}
