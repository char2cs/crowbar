package env_test

import (
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/tests/flows/soak/internal/env"
)

func TestPaceFrom(t *testing.T) {
	tests := []struct {
		name    string
		value   string
		want    time.Duration
		wantErr error
	}{
		{name: "unset is one second", want: time.Second},
		{name: "blank", value: "  ", want: env.DefaultPace},
		{name: "faster", value: "100ms", want: 100 * time.Millisecond},
		{name: "zero", value: "0s", wantErr: env.ErrNoPace},
		{name: "negative", value: "-100ms", wantErr: env.ErrNoPace},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := env.PaceFrom(lookupOf(tt.value))

			require.ErrorIs(t, err, tt.wantErr)
			assert.Equal(t, tt.want, got)
		})
	}
}

func TestPaceFromRejectsWhatIsNotADuration(t *testing.T) {
	for _, value := range []string{"fast", "100"} {
		t.Run(value, func(t *testing.T) {
			_, err := env.PaceFrom(lookupOf(value))

			require.ErrorContains(t, err, env.PaceVar)
		})
	}
}
