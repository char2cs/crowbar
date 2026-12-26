package overlay_test

import (
	"context"
	"testing"

	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/contract/overlay"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/domain/extension"
)

type contextCase struct {
	name      string
	unrelated bool
	owner     extension.ID
	want      bool
}

func TestOverlayOnlyFollowsItsContextAndOwner(t *testing.T) {
	tests := []contextCase{
		{name: "the call of the owner", owner: owner, want: true},
		{name: "another extension in the same call", owner: "other"},
		{name: "an unrelated context", unrelated: true, owner: owner},
	}
	for _, tt := range tests {
		t.Run(tt.name, tt.check)
	}
}

func (c contextCase) check(t *testing.T) {
	ctx := overlay.With(context.Background(), overlay.New(owner, newBase().ports()))
	if c.unrelated {
		ctx = context.Background()
	}

	_, held := overlay.For(ctx, c.owner)

	require.Equal(t, c.want, held)
}
