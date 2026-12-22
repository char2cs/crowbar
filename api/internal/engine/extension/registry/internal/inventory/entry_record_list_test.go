package inventory_test

import (
	"context"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/engine/extension/registry/internal/inventory"
	"github.com/char2cs/crowbar/api/internal/engine/extension/registry/internal/record"
)

type fakeLister struct {
	rows []*record.Entry
	err  error
}

func (f fakeLister) List(
	_ context.Context,
) (
	[]*record.Entry,
	error,
) {
	return f.rows, f.err
}

func TestRecordListDereferencesTheStoredRecords(t *testing.T) {
	tests := []struct {
		name   string
		lister fakeLister
		want   []record.Entry
		err    error
	}{
		{"two records", fakeLister{rows: []*record.Entry{{ID: "alpha"}, {ID: "beta"}}}, []record.Entry{{ID: "alpha"}, {ID: "beta"}}, nil},
		{"none", fakeLister{}, []record.Entry{}, nil},
		{"a failure", fakeLister{err: errRead}, nil, errRead},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := inventory.NewRecordList(fakeRegistrations{fakeLister: tt.lister}).List(context.Background())

			requireError(t, err, tt.err)
			assert.Equal(t, tt.want, got)
		})
	}
}

func requireError(
	t *testing.T,
	err error,
	want error,
) {
	t.Helper()
	if want == nil {
		require.NoError(t, err)
		return
	}
	require.ErrorIs(t, err, want)
}
