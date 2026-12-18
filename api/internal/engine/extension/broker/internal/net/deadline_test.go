package net

import (
	"testing"
	"time"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/model/ceiling"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/model/fault"
)

func TestDeadline(t *testing.T) {
	tests := []struct {
		name      string
		requested time.Duration
		want      time.Duration
		err       error
	}{
		{name: "zero is the default", want: ceiling.DefaultFetchTimeout},
		{name: "kept when in range", requested: time.Minute, want: time.Minute},
		{name: "cap is allowed", requested: ceiling.MaxFetchTimeout, want: ceiling.MaxFetchTimeout},
		{name: "past the cap", requested: ceiling.MaxFetchTimeout + time.Second, err: fault.ErrInvalid},
		{name: "negative", requested: -time.Second, err: fault.ErrInvalid},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := deadline(tt.requested)

			require.ErrorIs(t, err, tt.err)
			require.Equal(t, tt.want, got)
		})
	}
}
