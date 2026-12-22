package gated_test

import (
	"context"
	"errors"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/domain/extension"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/gate"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/gated"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/store/decoration/stored"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/store/decoration/subject"
)

var errOff = errors.New("off")

func gateFor(
	on extension.ID,
) gate.Gate {
	return gate.New(
		func(id extension.ID) bool { return id == on },
		func(extension.ID) error { return errOff },
	)
}

type decorationStore struct {
	writes []string
}

func (s *decorationStore) Get(
	context.Context,
	subject.Key,
) (
	[]stored.Item,
	error,
) {
	return []stored.Item{{}}, nil
}

func (s *decorationStore) Set(
	context.Context,
	subject.Key,
	[]stored.Item,
) error {
	s.writes = append(s.writes, "set")
	return nil
}

func (s *decorationStore) Clear(
	context.Context,
	subject.Key,
) error {
	s.writes = append(s.writes, "clear")
	return nil
}

func TestDecorations(t *testing.T) {
	tests := []struct {
		name string
		key  subject.Key
		want error
		made []string
	}{
		{name: "on", key: subject.Key{Owner: "demo"}, made: []string{"set", "clear"}},
		{name: "off", key: subject.Key{Owner: "other"}, want: errOff},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			held := &decorationStore{}
			through := gated.NewDecorations(gateFor("demo"), held)

			require.ErrorIs(t, through.Set(t.Context(), tt.key, nil), tt.want)
			require.ErrorIs(t, through.Clear(t.Context(), tt.key), tt.want)
			items, err := through.Get(t.Context(), tt.key)

			require.NoError(t, err)
			require.Len(t, items, 1)
			require.Equal(t, tt.made, held.writes)
		})
	}
}
