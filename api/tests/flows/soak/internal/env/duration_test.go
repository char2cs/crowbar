package env_test

import (
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/tests/flows/soak/internal/env"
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
		{name: "unset", want: env.DefaultDuration},
		{name: "blank", value: "  ", want: env.DefaultDuration},
		{name: "hours", value: "72h", want: 72 * time.Hour},
		{name: "seconds", value: "45s", want: 45 * time.Second},
		{name: "zero", value: "0s", wantErr: env.ErrNoDuration},
		{name: "negative", value: "-1m", wantErr: env.ErrNoDuration},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := env.DurationFrom(lookupOf(tt.value))

			require.ErrorIs(t, err, tt.wantErr)
			assert.Equal(t, tt.want, got)
		})
	}
}

func TestDurationFromRejectsGarbage(t *testing.T) {
	_, err := env.DurationFrom(lookupOf("soon"))

	require.Error(t, err)
}
