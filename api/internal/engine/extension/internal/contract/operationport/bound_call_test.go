package operationport_test

import (
	"context"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/contract/bound"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/contract/operationport"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/model"
)

func TestBoundCall(t *testing.T) {
	tests := []struct {
		name    string
		ctx     context.Context
		want    model.Context
		wantErr bool
	}{
		{name: "a bound call", ctx: bound.Bind(context.Background(), model.Context{SpaceID: "space-1"}), want: model.Context{SpaceID: "space-1"}},
		{name: "no bound call", ctx: context.Background(), wantErr: true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			call, err := operationport.BoundCall(tt.ctx)

			require.Equal(t, tt.wantErr, err != nil)
			require.Equal(t, tt.want, call)
		})
	}
}
