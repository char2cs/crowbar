package gate_test

import (
	"errors"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/domain/extension"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/gate"
)

var errOff = errors.New("off")

func gateFor(
	on ...extension.ID,
) gate.Gate {
	return gate.New(
		func(id extension.ID) bool {
			for _, held := range on {
				if held == id {
					return true
				}
			}
			return false
		},
		func(extension.ID) error { return errOff },
	)
}

func TestWrite(t *testing.T) {
	tests := []struct {
		name  string
		owner extension.ID
		want  error
		wrote bool
	}{
		{name: "an extension that is on writes", owner: "demo", wrote: true},
		{name: "one that is not is refused", owner: "other", want: errOff},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			wrote := false

			err := gateFor("demo").Write(tt.owner, func() error {
				wrote = true
				return nil
			})

			require.ErrorIs(t, err, tt.want)
			require.Equal(t, tt.wrote, wrote)
		})
	}
}

func TestClearWaitsForTheWritesInFlight(t *testing.T) {
	through := gateFor("demo")
	writing, finish := make(chan struct{}), make(chan struct{})
	var order []string
	written := make(chan error, 1)
	go func() {
		written <- through.Write("demo", func() error {
			close(writing)
			<-finish
			order = append(order, "written")
			return nil
		})
	}()
	<-writing
	cleared := make(chan error, 1)
	go func() {
		cleared <- through.Clear(func() error {
			order = append(order, "cleared")
			return nil
		})
	}()
	close(finish)

	require.NoError(t, <-written)
	require.NoError(t, <-cleared)
	require.Equal(t, []string{"written", "cleared"}, order)
}
