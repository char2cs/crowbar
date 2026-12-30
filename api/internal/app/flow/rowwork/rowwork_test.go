package rowwork_test

import (
	"context"
	"errors"
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/char2cs/crowbar/api/internal/app/flow/rowwork"
	"github.com/char2cs/crowbar/api/internal/domain/event"
	"github.com/char2cs/crowbar/api/internal/domain/folder/work"
)

type journal struct {
	facts []event.Fact
	err   error
	heard chan struct{}
}

func (j *journal) Append(
	_ context.Context,
	fact event.Fact,
) error {
	j.facts = append(j.facts, fact)
	j.heard <- struct{}{}
	return j.err
}

type ids struct{}

func (ids) New() string {
	return "id-1"
}

func TestAnnounce(t *testing.T) {
	tests := []struct {
		name string
		err  error
		rows []work.Row
	}{
		{"one change", nil, []work.Row{{Space: "s", Folder: "f"}}},
		{"every change, also two of one row", nil, []work.Row{{Space: "s", Folder: "f"}, {Space: "s", Folder: "f"}}},
		{"a failing journal does not end the announcing", errors.New("full"), []work.Row{{Space: "s", Folder: "f"}, {Space: "s", Folder: "g"}}},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			changed := make(chan work.Row, len(tc.rows))
			for _, row := range tc.rows {
				changed <- row
			}
			events := &journal{err: tc.err, heard: make(chan struct{}, len(tc.rows))}
			ctx, stop := context.WithCancel(t.Context())
			done := make(chan struct{})

			go func() {
				defer close(done)
				rowwork.Announce(ctx, changed, events, ids{})
			}()
			for range tc.rows {
				<-events.heard
			}
			stop()
			<-done

			var want []event.Fact
			for _, row := range tc.rows {
				want = append(want, event.Fact{ID: "id-1", Name: event.FolderChanged, Space: row.Space, Target: row.Folder})
			}
			assert.Equal(t, want, events.facts)
		})
	}
}

func TestAnnounce_WithNothingToHearItWaitsToBeStopped(t *testing.T) {
	ctx, stop := context.WithCancel(t.Context())
	stop()
	events := &journal{}

	rowwork.Announce(ctx, nil, events, ids{})

	assert.Empty(t, events.facts)
}
