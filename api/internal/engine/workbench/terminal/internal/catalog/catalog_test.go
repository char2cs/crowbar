package catalog_test

import (
	"context"
	"errors"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/engine/workbench/terminal/internal/catalog"
	profilerow "github.com/char2cs/crowbar/api/internal/engine/workbench/terminal/internal/store/profile"
)

var errBackend = errors.New("backend down")

type fakeBackend struct {
	rows   map[string]profilerow.Row
	failed error
}

func (f *fakeBackend) List(
	_ context.Context,
) (
	rows []profilerow.Row,
	err error,
) {
	if f.failed != nil {
		return nil, f.failed
	}
	for _, row := range f.rows {
		rows = append(rows, row)
	}
	return rows, nil
}

func (f *fakeBackend) Get(
	_ context.Context,
	id string,
) (
	profilerow.Row,
	bool,
	error,
) {
	if f.failed != nil {
		return profilerow.Row{}, false, f.failed
	}
	row, ok := f.rows[id]
	return row, ok, nil
}

func (f *fakeBackend) Create(
	_ context.Context,
	row profilerow.Row,
) (
	profilerow.Row,
	error,
) {
	if f.failed != nil {
		return profilerow.Row{}, f.failed
	}
	row.ID = "new"
	f.rows[row.ID] = row
	return row, nil
}

func (f *fakeBackend) Update(
	_ context.Context,
	row profilerow.Row,
) (
	profilerow.Row,
	error,
) {
	if f.failed != nil {
		return profilerow.Row{}, f.failed
	}
	f.rows[row.ID] = row
	return row, nil
}

func (f *fakeBackend) Delete(
	_ context.Context,
	id string,
) error {
	if f.failed != nil {
		return f.failed
	}
	delete(f.rows, id)
	return nil
}

func newCatalog(
	failed error,
) (
	*catalog.Catalog,
	*fakeBackend,
) {
	backend := &fakeBackend{
		rows: map[string]profilerow.Row{
			"p": {ID: "p", Name: "Build", Shell: "/bin/zsh", StartupDirectory: "/w", StartupCommands: profilerow.Commands{"make"}, Icon: "i", Color: "c"},
		},
		failed: failed,
	}
	return catalog.New(backend, backend), backend
}

func TestCatalog_Reads(t *testing.T) {
	want := catalog.Profile{
		ID: "p", Name: "Build", Shell: "/bin/zsh", StartupDirectory: "/w", StartupCommands: []string{"make"}, Icon: "i", Color: "c",
	}
	tests := []struct {
		name    string
		failed  error
		call    func(c *catalog.Catalog) (any, error)
		want    any
		wantErr error
	}{
		{
			name: "list maps rows to profiles",
			call: func(c *catalog.Catalog) (any, error) { return c.List(context.Background()) },
			want: []catalog.Profile{want},
		},
		{
			name: "get maps a row to a profile",
			call: func(c *catalog.Catalog) (any, error) { return c.Get(context.Background(), "p") },
			want: want,
		},
		{
			name:    "get reports an unknown profile",
			call:    func(c *catalog.Catalog) (any, error) { return c.Get(context.Background(), "missing") },
			want:    catalog.Profile{},
			wantErr: catalog.ErrNotFound,
		},
		{
			name:    "list wraps a backend failure",
			failed:  errBackend,
			call:    func(c *catalog.Catalog) (any, error) { return c.List(context.Background()) },
			want:    []catalog.Profile(nil),
			wantErr: errBackend,
		},
		{
			name:    "get wraps a backend failure",
			failed:  errBackend,
			call:    func(c *catalog.Catalog) (any, error) { return c.Get(context.Background(), "p") },
			want:    catalog.Profile{},
			wantErr: errBackend,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			c, _ := newCatalog(tt.failed)

			got, err := tt.call(c)

			if tt.wantErr != nil {
				require.ErrorIs(t, err, tt.wantErr)
			} else {
				require.NoError(t, err)
			}
			assert.Equal(t, tt.want, got)
		})
	}
}

func TestCatalog_Writes(t *testing.T) {
	input := catalog.Profile{ID: "p", Name: "Renamed", StartupCommands: []string{"a", "b"}}
	tests := []struct {
		name     string
		failed   error
		call     func(c *catalog.Catalog) (catalog.Profile, error)
		wantRow  profilerow.Row
		wantGone bool
		wantErr  error
	}{
		{
			name:    "create stores the row",
			call:    func(c *catalog.Catalog) (catalog.Profile, error) { return c.Create(context.Background(), input) },
			wantRow: profilerow.Row{ID: "new", Name: "Renamed", StartupCommands: profilerow.Commands{"a", "b"}},
		},
		{
			name:    "update stores the row",
			call:    func(c *catalog.Catalog) (catalog.Profile, error) { return c.Update(context.Background(), input) },
			wantRow: profilerow.Row{ID: "p", Name: "Renamed", StartupCommands: profilerow.Commands{"a", "b"}},
		},
		{
			name: "delete removes the row",
			call: func(c *catalog.Catalog) (catalog.Profile, error) {
				return catalog.Profile{}, c.Delete(context.Background(), "p")
			},
			wantGone: true,
		},
		{
			name:    "create wraps a backend failure",
			failed:  errBackend,
			call:    func(c *catalog.Catalog) (catalog.Profile, error) { return c.Create(context.Background(), input) },
			wantErr: errBackend,
		},
		{
			name:    "update wraps a backend failure",
			failed:  errBackend,
			call:    func(c *catalog.Catalog) (catalog.Profile, error) { return c.Update(context.Background(), input) },
			wantErr: errBackend,
		},
		{
			name:   "delete wraps a backend failure",
			failed: errBackend,
			call: func(c *catalog.Catalog) (catalog.Profile, error) {
				return catalog.Profile{}, c.Delete(context.Background(), "p")
			},
			wantErr: errBackend,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			c, backend := newCatalog(tt.failed)

			_, err := tt.call(c)

			if tt.wantErr != nil {
				require.ErrorIs(t, err, tt.wantErr)
				return
			}
			require.NoError(t, err)
			if tt.wantGone {
				assert.NotContains(t, backend.rows, "p")
				return
			}
			assert.Equal(t, tt.wantRow, backend.rows[tt.wantRow.ID])
		})
	}
}
