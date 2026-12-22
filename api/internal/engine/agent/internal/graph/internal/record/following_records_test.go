package record_test

import (
	"context"
	"errors"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/graph/internal/record"
	modelrecord "github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/record"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/spawn/supplier"
)

type oneRecord struct {
	supplier.Records
	explicit string
}

func (o oneRecord) Get(
	_ context.Context,
	id string,
) (
	modelrecord.Record,
	error,
) {
	return modelrecord.Record{ID: id, PermissionLevel: o.explicit, PermissionLevelExplicit: o.explicit != ""}, nil
}

type defaultLevel struct {
	level string
	err   error
}

func (d defaultLevel) Get(
	context.Context,
) (
	string,
	error,
) {
	return d.level, d.err
}

func (defaultLevel) Set(
	context.Context,
	string,
) error {
	return nil
}

func TestFollowingRecordsGet(t *testing.T) {
	boom := errors.New("store down")
	tests := []struct {
		name     string
		explicit string
		failWith error
		want     string
		wantErr  error
	}{
		{name: "inherited follows the default", want: "full-auto"},
		{name: "explicit keeps itself", explicit: "trusted", want: "trusted"},
		{name: "explicit ignores a failing default", explicit: "trusted", failWith: boom, want: "trusted"},
		{name: "inherited surfaces a failing default", failWith: boom, wantErr: boom},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			following := record.NewFollowingRecords(oneRecord{explicit: tt.explicit}, defaultLevel{level: "full-auto", err: tt.failWith})

			got, err := following.Get(t.Context(), "t1")

			require.ErrorIs(t, err, tt.wantErr)
			assert.Equal(t, tt.want, got.PermissionLevel)
		})
	}
}
