package catalog_test

import (
	"context"
	"errors"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/engine/workbench/terminal/internal/catalog"
	profilerow "github.com/char2cs/crowbar/api/internal/engine/workbench/terminal/store/profile"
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
	c *catalog.Catalog,
	backend *fakeBackend,
) {
	backend = &fakeBackend{rows: storedRows(), failed: failed}
	return catalog.New(backend), backend
}

func storedRows() map[string]profilerow.Row {
	return map[string]profilerow.Row{
		"p": {ID: "p", Name: "Build", Shell: "/bin/zsh", StartupDirectory: "/w", StartupCommands: profilerow.Commands{"make"}, Icon: "i", Color: "c"},
	}
}

type outcome struct {
	value any
	err   error
}

func listProfiles(
	c *catalog.Catalog,
) outcome {
	value, err := c.Profiles(context.Background())
	return outcome{value: value, err: err}
}

func getKnown(
	c *catalog.Catalog,
) outcome {
	value, err := c.Profile(context.Background(), "p")
	return outcome{value: value, err: err}
}

func getMissing(
	c *catalog.Catalog,
) outcome {
	value, err := c.Profile(context.Background(), "missing")
	return outcome{value: value, err: err}
}

func TestCatalog_Reads(t *testing.T) {
	want := catalog.Profile{
		ID: "p", Name: "Build", Shell: "/bin/zsh", StartupDirectory: "/w", StartupCommands: []string{"make"}, Icon: "i", Color: "c",
	}
	tests := []struct {
		name    string
		failed  error
		call    func(c *catalog.Catalog) outcome
		want    any
		wantErr error
	}{
		{name: "list maps rows to profiles", call: listProfiles, want: []catalog.Profile{want}},
		{name: "get maps a row to a profile", call: getKnown, want: want},
		{name: "get reports an unknown profile", call: getMissing, want: catalog.Profile{}, wantErr: catalog.ErrNotFound},
		{name: "list wraps a backend failure", failed: errBackend, call: listProfiles, want: []catalog.Profile(nil), wantErr: errBackend},
		{name: "get wraps a backend failure", failed: errBackend, call: getKnown, want: catalog.Profile{}, wantErr: errBackend},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			c, _ := newCatalog(tt.failed)

			got := tt.call(c)

			require.ErrorIs(t, got.err, tt.wantErr)
			assert.Equal(t, tt.want, got.value)
		})
	}
}

func renamed() catalog.Profile {
	return catalog.Profile{ID: "p", Name: "Renamed", StartupCommands: []string{"a", "b"}}
}

func createRenamed(
	c *catalog.Catalog,
) error {
	_, err := c.Create(context.Background(), renamed())
	return err
}

func updateRenamed(
	c *catalog.Catalog,
) error {
	_, err := c.Update(context.Background(), renamed())
	return err
}

func deleteKnown(
	c *catalog.Catalog,
) error {
	return c.Delete(context.Background(), "p")
}

func TestCatalog_Writes(t *testing.T) {
	renamedRow := profilerow.Row{ID: "p", Name: "Renamed", StartupCommands: profilerow.Commands{"a", "b"}}
	tests := []struct {
		name     string
		failed   error
		call     func(c *catalog.Catalog) error
		wantRows map[string]profilerow.Row
		wantErr  error
	}{
		{
			name:     "create stores the row",
			call:     createRenamed,
			wantRows: map[string]profilerow.Row{"p": storedRows()["p"], "new": {ID: "new", Name: "Renamed", StartupCommands: profilerow.Commands{"a", "b"}}},
		},
		{name: "update stores the row", call: updateRenamed, wantRows: map[string]profilerow.Row{"p": renamedRow}},
		{name: "delete removes the row", call: deleteKnown, wantRows: map[string]profilerow.Row{}},
		{name: "create wraps a backend failure", failed: errBackend, call: createRenamed, wantRows: storedRows(), wantErr: errBackend},
		{name: "update wraps a backend failure", failed: errBackend, call: updateRenamed, wantRows: storedRows(), wantErr: errBackend},
		{name: "delete wraps a backend failure", failed: errBackend, call: deleteKnown, wantRows: storedRows(), wantErr: errBackend},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			c, backend := newCatalog(tt.failed)

			err := tt.call(c)

			require.ErrorIs(t, err, tt.wantErr)
			assert.Equal(t, tt.wantRows, backend.rows)
		})
	}
}
