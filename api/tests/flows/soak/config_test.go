package soak_test

import (
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/tests/flows/soak"
)

func lookupOf(
	value string,
) func(string) string {
	return func(
		string,
	) string {
		return value
	}
}

func TestDurationFrom(t *testing.T) {
	tests := []struct {
		name    string
		value   string
		want    time.Duration
		wantErr error
	}{
		{name: "unset", want: soak.DefaultDuration},
		{name: "blank", value: "  ", want: soak.DefaultDuration},
		{name: "hours", value: "72h", want: 72 * time.Hour},
		{name: "seconds", value: "45s", want: 45 * time.Second},
		{name: "zero", value: "0s", wantErr: soak.ErrNoDuration},
		{name: "negative", value: "-1m", wantErr: soak.ErrNoDuration},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := soak.DurationFrom(lookupOf(tt.value))

			require.ErrorIs(t, err, tt.wantErr)
			assert.Equal(t, tt.want, got)
		})
	}
}

func TestDurationFromRejectsGarbage(t *testing.T) {
	_, err := soak.DurationFrom(lookupOf("soon"))

	require.Error(t, err)
}

func TestRequireFakes(t *testing.T) {
	tests := []struct {
		name    string
		fakes   string
		wantErr error
	}{
		{name: "unset refuses", wantErr: soak.ErrNoFakes},
		{name: "set passes", fakes: t.TempDir()},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Setenv("CROWBAR_FLOWS_FAKES", tt.fakes)

			err := soak.RequireFakes()

			require.ErrorIs(t, err, tt.wantErr)
		})
	}
}
