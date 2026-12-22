package deliver_test

import (
	"context"
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/graph/internal/deliver"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model"
)

type gestures struct {
	interrupted *[]string
}

func (g gestures) For(
	_ context.Context,
	runner model.Runner,
) func(context.Context) {
	if g.interrupted == nil {
		return nil
	}
	return func(context.Context) { *g.interrupted = append(*g.interrupted, runner.ID) }
}

func TestPromptInterrupts_ARunnerWithNoInterruptGestureIsNotInterrupted(t *testing.T) {
	var interrupted []string
	tests := []struct {
		name string
		have gestures
		want bool
	}{
		{name: "no gesture"},
		{name: "a gesture is sent", have: gestures{interrupted: &interrupted}, want: true},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got := deliver.NewPromptInterrupts(tc.have).Interrupt(t.Context(), model.Runner{ID: "r1"})

			assert.Equal(t, tc.want, got)
		})
	}
	assert.Equal(t, []string{"r1"}, interrupted)
}
