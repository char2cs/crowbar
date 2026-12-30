package containment_test

import (
	"context"
	"errors"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/domain/extension"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/containment"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/crash"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/ending"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/model/ceiling"
	wasmcrash "github.com/char2cs/crowbar/api/internal/engine/extension/runtime/crash"
)

type endingCase struct {
	name   string
	ending error
}

func TestADeadCallEndsBeforeItsStateChangeIsTold(t *testing.T) {
	tests := []endingCase{
		{name: "the ending succeeds"},
		{name: "the ending's failure is reported", ending: errors.New("ending failed")},
	}
	for _, tt := range tests {
		t.Run(tt.name, tt.check)
	}
}

type orderLog struct {
	steps []string
}

func (l *orderLog) told(
	extension.ID,
	crash.State,
) {
	l.steps = append(l.steps, "told")
}

func unreachableCall(
	context.Context,
) (
	[]any,
	error,
) {
	return nil, &wasmcrash.Error{Action: "call", Cause: errors.New("unreachable")}
}

func (tt endingCase) check(t *testing.T) {
	log := &orderLog{}
	c := containment.New((&fakeClock{}).Now, log.told, unheeded)
	ctx := ending.With(context.Background(), func(error) error {
		log.steps = append(log.steps, "ended")
		return tt.ending
	})

	var err error
	for range ceiling.FailuresInARow {
		_, err = c.Runner.Job("refresh")(ctx, git, unreachableCall)
	}

	require.Equal(t, []string{"ended", "ended", "ended", "told"}, log.steps)
	require.ErrorContains(t, err, "call crashed: trapped")
	if tt.ending != nil {
		require.ErrorIs(t, err, tt.ending)
	}
}
