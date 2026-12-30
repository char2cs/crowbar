package running_test

import (
	"context"
	"errors"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/host"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/running"
)

var errBroken = errors.New("broken")

type marks struct {
	events []string
	enter  error
	leave  error
}

func (m *marks) Enter(
	id extensionID,
) error {
	m.events = append(m.events, "enter "+id.String())
	return m.enter
}

func (m *marks) Leave(
	id extensionID,
) error {
	m.events = append(m.events, "leave "+id.String())
	return m.leave
}

func (m *marks) MarkClean() error {
	return nil
}

func TestMarker(t *testing.T) {
	tests := []struct {
		name    string
		run     func(guard running.Guard) host.Runner
		enter   error
		leave   error
		events  []string
		wantErr error
	}{
		{name: "a standard call is marked while it runs", run: func(g running.Guard) host.Runner { return g.Standard }, events: []string{"enter demo", "leave demo"}},
		{name: "a pulled call is marked too", run: func(g running.Guard) host.Runner { return g.Pulled }, events: []string{"enter demo", "leave demo"}},
		{name: "a job is marked too", run: func(g running.Guard) host.Runner { return g.Job("poll") }, events: []string{"enter demo", "leave demo"}},
		{name: "a call that cannot be marked does not run", run: func(g running.Guard) host.Runner { return g.Standard }, enter: errBroken, events: []string{"enter demo"}, wantErr: errBroken},
		{name: "a mark that cannot be cleared is reported", run: func(g running.Guard) host.Runner { return g.Standard }, leave: errBroken, events: []string{"enter demo", "leave demo"}, wantErr: errBroken},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			given := newWorld(t)
			given.inflight.enter, given.inflight.leave = tt.enter, tt.leave
			_, guard := given.build()

			_, err := tt.run(guard)(context.Background(), demoID, silentCall)

			require.ErrorIs(t, err, tt.wantErr)
			assert.Equal(t, tt.events, given.inflight.events)
		})
	}
}
