package thread_test

import (
	"context"
	"errors"
	"testing"

	asynxModels "github.com/char2cs/asynx/models"
	"github.com/stretchr/testify/assert"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/thread"
)

type parkedRecorder struct {
	got []string
}

func (p *parkedRecorder) park(
	_ context.Context,
	id string,
	_ error,
) {
	p.got = append(p.got, id)
}

type parkedCase struct {
	name string
	err  error
	want []string
}

func (c parkedCase) run(
	t *testing.T,
) {
	recorder := &parkedRecorder{}
	handler := thread.ParkedHandler(recorder.park)

	handler(t.Context(), asynxModels.Event[thread.Record]{Aggregate: thread.Record{ID: "t1"}}, c.err, 1)

	assert.Equal(t, c.want, recorder.got)
}

func TestParkedHandlerReportsOnlyAParkedDelivery(t *testing.T) {
	tests := []parkedCase{
		{name: "a parked delivery is reported with its thread", err: asynxModels.ErrDeliveryParked, want: []string{"t1"}},
		{name: "a retrying delivery is not", err: errors.New("busy")},
	}
	for _, tt := range tests {
		t.Run(tt.name, tt.run)
	}
}
