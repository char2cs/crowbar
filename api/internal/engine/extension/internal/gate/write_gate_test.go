package gate_test

import (
	"errors"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/domain/extension"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/gate"
)

var errOff = errors.New("off")

type only extension.ID

func (o only) on(
	id extension.ID,
) bool {
	return id == extension.ID(o)
}

func refuse(
	extension.ID,
) error {
	return errOff
}

func gateFor(
	on extension.ID,
) gate.Gate {
	return gate.New(only(on).on, refuse)
}

type writeCase struct {
	name  string
	owner extension.ID
	want  error
	wrote bool
}

func TestWrite(t *testing.T) {
	tests := []writeCase{
		{name: "an extension that is on writes", owner: "demo", wrote: true},
		{name: "one that is not is refused", owner: "other", want: errOff},
	}
	for _, tt := range tests {
		t.Run(tt.name, tt.check)
	}
}

func (tt writeCase) check(t *testing.T) {
	wrote := false

	err := gateFor("demo").Write(tt.owner, func() error {
		wrote = true
		return nil
	})

	require.ErrorIs(t, err, tt.want)
	require.Equal(t, tt.wrote, wrote)
}

func TestClearWaitsForTheWritesInFlight(t *testing.T) {
	through := gateFor("demo")
	held := &heldWrite{writing: make(chan struct{}), finish: make(chan struct{})}
	written := make(chan error, 1)
	go func() { written <- through.Write("demo", held.write) }()
	<-held.writing
	cleared := make(chan error, 1)
	go func() { cleared <- through.Clear(held.clear) }()
	close(held.finish)

	require.NoError(t, <-written)
	require.NoError(t, <-cleared)
	require.Equal(t, []string{"written", "cleared"}, held.order)
}

type heldWrite struct {
	writing chan struct{}
	finish  chan struct{}
	order   []string
}

func (h *heldWrite) write() error {
	close(h.writing)
	<-h.finish
	h.order = append(h.order, "written")
	return nil
}

func (h *heldWrite) clear() error {
	h.order = append(h.order, "cleared")
	return nil
}
