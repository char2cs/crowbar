package gated_test

import (
	"context"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/domain/event"
	"github.com/char2cs/crowbar/api/internal/domain/extension"
	"github.com/char2cs/crowbar/api/internal/domain/operation"
	"github.com/char2cs/crowbar/api/internal/domain/thread"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/gated"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/model"
)

type startingLog struct {
	starts int
}

func (s *startingLog) Start(
	context.Context,
	extension.ID,
	string,
	operation.Kind,
	string,
	model.FolderKey,
	thread.ID,
	event.Origin,
) (
	string,
	error,
) {
	s.starts++
	return "op-1", nil
}

func TestStarter(t *testing.T) {
	tests := []struct {
		name  string
		owner extension.ID
		want  error
		id    string
		made  int
	}{
		{name: "on", owner: "demo", id: "op-1", made: 1},
		{name: "off", owner: "other", want: errOff},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			held := &startingLog{}

			id, err := gated.NewStarter(gateFor("demo"), held).Start(t.Context(), tt.owner, "space", "demo.job", "job", "", "", event.UserOrigin())

			require.ErrorIs(t, err, tt.want)
			require.Equal(t, tt.id, id)
			require.Equal(t, tt.made, held.starts)
		})
	}
}
