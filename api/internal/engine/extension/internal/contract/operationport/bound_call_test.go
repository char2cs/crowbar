package operationport_test

import (
	"context"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/contract/bound"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/contract/operationport"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/model"
)

func bindCall(
	ctx context.Context,
) context.Context {
	return bound.Bind(ctx, model.Context{SpaceID: "space-1"})
}

func TestBoundCall(t *testing.T) {
	tests := []struct {
		name    string
		bind    func(context.Context) context.Context
		want    model.Context
		wantErr bool
	}{
		{name: "a bound call", bind: bindCall, want: model.Context{SpaceID: "space-1"}},
		{name: "no bound call", bind: func(ctx context.Context) context.Context { return ctx }, wantErr: true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			call, err := operationport.BoundCall(tt.bind(context.Background()))

			require.Equal(t, tt.wantErr, err != nil)
			require.Equal(t, tt.want, call)
		})
	}
}
