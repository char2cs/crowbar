package gated_test

import (
	"context"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/gated"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/store/constraint"
)

type constraintStore struct {
	writes []string
}

func (s *constraintStore) Set(
	context.Context,
	string,
	string,
	[]constraint.Rule,
) error {
	s.writes = append(s.writes, "set")
	return nil
}

func (s *constraintStore) Clear(
	context.Context,
	string,
	string,
) error {
	s.writes = append(s.writes, "clear")
	return nil
}

func TestConstraints(t *testing.T) {
	tests := []struct {
		name  string
		owner string
		want  error
		made  []string
	}{
		{name: "on", owner: "demo", made: []string{"set", "clear"}},
		{name: "off", owner: "other", want: errOff},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			held := &constraintStore{}
			through := gated.NewConstraints(gateFor("demo"), held)

			require.ErrorIs(t, through.Set(t.Context(), tt.owner, "f1", nil), tt.want)
			require.ErrorIs(t, through.Clear(t.Context(), tt.owner, "f1"), tt.want)

			require.Equal(t, tt.made, held.writes)
		})
	}
}
