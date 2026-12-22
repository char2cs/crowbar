package gated_test

import (
	"context"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/domain/extension"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/gated"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/model"
)

type ignoreSetter struct {
	writes int
}

func (s *ignoreSetter) SetIgnorePatterns(
	context.Context,
	extension.ID,
	string,
	model.FolderKey,
	[]string,
) error {
	s.writes++
	return nil
}

func TestIgnores(t *testing.T) {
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
			held := &ignoreSetter{}

			err := gated.NewIgnores(gateFor("demo"), held).SetIgnorePatterns(t.Context(), tt.owner, "space", "key", nil)

			require.ErrorIs(t, err, tt.want)
			require.Equal(t, tt.made, held.writes)
		})
	}
}
