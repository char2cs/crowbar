package structure_test

import (
	"context"
	"errors"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/app/flow/structure"
	"github.com/char2cs/crowbar/api/internal/domain/folder/threadview"
	domainthread "github.com/char2cs/crowbar/api/internal/domain/thread"
)

type deleted struct {
	ids     []string
	read    error
	deleted error
	dropped error
	rows    []string
}

func (d *deleted) Get(
	context.Context,
	domainthread.ID,
) (
	threadview.Info,
	error,
) {
	return threadview.Info{SpaceID: "s"}, d.read
}

func (d *deleted) Delete(
	context.Context,
	domainthread.ID,
) (
	[]string,
	error,
) {
	return d.ids, d.deleted
}

func (d *deleted) Drop(
	_ context.Context,
	space string,
	id domainthread.ID,
	_ threadview.Working,
) error {
	d.rows = append(d.rows, space+"/"+id.String())
	return d.dropped
}

func TestThreadDeleter(t *testing.T) {
	failure := errors.New("disk")
	tests := []struct {
		name    string
		world   deleted
		rows    []string
		wantErr error
	}{
		{name: "drops the row of each thread taken", world: deleted{ids: []string{"sub", "top"}}, rows: []string{"s/sub", "s/top"}},
		{name: "a thread it cannot read is kept", world: deleted{ids: []string{"top"}, read: failure}, wantErr: failure},
		{name: "a refused delete keeps the rows", world: deleted{ids: []string{"top"}, deleted: failure}, wantErr: failure},
		{name: "a row it cannot drop is reported after the rest", world: deleted{ids: []string{"sub", "top"}, dropped: failure}, rows: []string{"s/sub", "s/top"}, wantErr: failure},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			world := tc.world

			err := structure.NewThreadDeleter(&world, &world, nil).Delete(t.Context(), "top")

			require.ErrorIs(t, err, tc.wantErr)
			require.Equal(t, tc.rows, world.rows)
		})
	}
}
