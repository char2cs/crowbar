package gated_test

import (
	"context"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/domain/extension"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/contract/loghost/logstatus"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/gated"
)

type statusBook struct {
	writes int
}

func (s *statusBook) Replace(
	context.Context,
	extension.ID,
	[]logstatus.Line,
) error {
	s.writes++
	return nil
}

func (s *statusBook) ReplaceFacts(
	context.Context,
	extension.ID,
	logstatus.Facts,
) error {
	s.writes++
	return nil
}

func TestStatuses(t *testing.T) {
	tests := []struct {
		name  string
		owner extension.ID
		want  error
		made  int
	}{
		{name: "on", owner: "demo", made: 1},
		{name: "off", owner: "other", want: errOff},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			held := &statusBook{}

			err := gated.NewStatuses(gateForDemo(), held).Replace(t.Context(), tt.owner, nil)

			require.ErrorIs(t, err, tt.want)
			require.ErrorIs(t, gated.NewStatuses(gateForDemo(), held).ReplaceFacts(t.Context(), tt.owner, logstatus.Facts{}), tt.want)
			require.Equal(t, 2*tt.made, held.writes)
		})
	}
}
