package rowwork_test

import (
	"context"
	"errors"
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/char2cs/crowbar/api/internal/app/flow/rowwork"
	"github.com/char2cs/crowbar/api/internal/domain/event"
	"github.com/char2cs/crowbar/api/internal/domain/folder/row"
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
		rows []row.Ref
	}{
		{"one change", nil, []row.Ref{{Space: "s", Folder: "f"}}},
		{"every change, also two of one row", nil, []row.Ref{{Space: "s", Folder: "f"}, {Space: "s", Folder: "f"}}},
		{"a failing journal does not end the announcing", errors.New("full"), []row.Ref{{Space: "s", Folder: "f"}, {Space: "s", Folder: "g"}}},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			facts := announced(t, tc.rows, tc.err)

			assert.Equal(t, factsFor(tc.rows), facts)
		})
	}
}

func announced(
	t *testing.T,
	rows []row.Ref,
	failure error,
) []event.Fact {
	t.Helper()
	changed := make(chan row.Ref, len(rows))
	for _, changedRow := range rows {
		changed <- changedRow
	}
	events := &journal{err: failure, heard: make(chan struct{}, len(rows))}
	ctx, stop := context.WithCancel(t.Context())
	done := make(chan struct{})
	go func() {
		defer close(done)
		rowwork.Announce(ctx, changed, events, ids{})
	}()
	for range rows {
		<-events.heard
	}
	stop()
	<-done
	return events.facts
}

func factsFor(
	rows []row.Ref,
) (
	facts []event.Fact,
) {
	for _, changed := range rows {
		facts = append(facts, event.Fact{ID: "id-1", Name: event.FolderChanged, Space: changed.Space, Target: changed.Folder})
	}
	return facts
}

func TestAnnounce_WithNothingToHearItWaitsToBeStopped(t *testing.T) {
	ctx, stop := context.WithCancel(t.Context())
	stop()
	events := &journal{}

	rowwork.Announce(ctx, nil, events, ids{})

	assert.Empty(t, events.facts)
}
