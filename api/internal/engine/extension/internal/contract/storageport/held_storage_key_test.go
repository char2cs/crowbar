package storageport_test

import (
	"context"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/domain/extension"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/contract/storageport"
)

func TestHeldStorageOnlyFollowsItsContextAndOwner(t *testing.T) {
	inside := storageport.WithHeld(context.Background(), storageport.NewHeld(owner, newBase().ports()))
	tests := []struct {
		name  string
		ctx   context.Context
		owner extension.ID
		want  bool
	}{
		{name: "the call of the owner", ctx: inside, owner: owner, want: true},
		{name: "another extension in the same call", ctx: inside, owner: "other"},
		{name: "an unrelated context", ctx: context.Background(), owner: owner},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, held := storageport.HeldFor(tt.ctx, tt.owner)

			require.Equal(t, tt.want, held)
		})
	}
}
