package process_test

import (
	"context"
	"testing"

	brokermodel "github.com/char2cs/crowbar/api/internal/engine/extension/broker/internal/model"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/domain"
	"github.com/char2cs/crowbar/api/internal/engine/extension/broker/internal/process"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/model/fault"
)

type scopeCase struct {
	name  string
	scope brokermodel.StopScope
	want  []error
}

func checkScope(
	t *testing.T,
	tt scopeCase,
) {
	t.Helper()
	fx := newFixture(t, testLimits())
	specs := []struct {
		owner    domain.ExtensionID
		template string
	}{{ownerA, "git"}, {ownerA, "gh"}, {ownerB, "git"}}
	procs := make([]*process.Process, len(specs))
	for index, entry := range specs {
		spec := fx.shell(entry.owner, holdScript, newGate(t))
		spec.Template = entry.template
		procs[index] = fx.run(t, spec)
	}

	fx.runner.Drain(context.Background(), tt.scope)
	for index, proc := range procs {
		ctx, cancel := context.WithTimeout(context.Background(), queueDeadline)
		_, err := proc.Wait(ctx)
		cancel()
		require.ErrorIs(t, err, tt.want[index])
	}
}

func TestDrainScope(t *testing.T) {
	tests := []scopeCase{
		{
			name:  "everything",
			scope: brokermodel.StopScope{},
			want:  []error{fault.ErrCancelled, fault.ErrCancelled, fault.ErrCancelled},
		},
		{
			name:  "one extension",
			scope: brokermodel.StopScope{Owner: ownerA},
			want:  []error{fault.ErrCancelled, fault.ErrCancelled, context.DeadlineExceeded},
		},
		{
			name:  "one grant",
			scope: brokermodel.StopScope{Owner: ownerA, Template: "git"},
			want:  []error{fault.ErrCancelled, context.DeadlineExceeded, context.DeadlineExceeded},
		},
		{
			name:  "one template of every extension",
			scope: brokermodel.StopScope{Template: "git"},
			want:  []error{fault.ErrCancelled, context.DeadlineExceeded, fault.ErrCancelled},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) { checkScope(t, tt) })
	}
}
