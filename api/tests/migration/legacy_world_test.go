package migration

import (
	"context"
	"errors"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/core/migrate"
)

func countingImpl(
	counts migrate.Counts,
	err error,
) migrate.Impl {
	return migrate.Impl{Apply: func(
		context.Context,
		migrate.Env,
		*migrate.Checkpoints,
	) (
		migrate.Counts,
		error,
	) {
		return counts, err
	}}
}

func TestChain(t *testing.T) {
	failure := errors.New("step failed")
	tests := []struct {
		name    string
		impls   []migrate.Impl
		want    migrate.Counts
		wantErr error
	}{
		{name: "no impls total nothing", want: migrate.Counts{}},
		{
			name:  "counts of every impl add up",
			impls: []migrate.Impl{countingImpl(migrate.Counts{"a": 1, "b": 2}, nil), countingImpl(migrate.Counts{"a": 3}, nil)},
			want:  migrate.Counts{"a": 4, "b": 2},
		},
		{
			name:    "the first failure stops the chain",
			impls:   []migrate.Impl{countingImpl(nil, failure), countingImpl(migrate.Counts{"a": 1}, nil)},
			wantErr: failure,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := chain(tt.impls...).Apply(context.Background(), migrate.Env{}, nil)
			assertChained(t, tt.want, tt.wantErr, got, err)
		})
	}
}

func assertChained(
	t *testing.T,
	want migrate.Counts,
	wantErr error,
	got migrate.Counts,
	err error,
) {
	t.Helper()
	if wantErr != nil {
		assert.ErrorIs(t, err, wantErr)
		return
	}
	require.NoError(t, err)
	assert.Equal(t, want, got)
}
