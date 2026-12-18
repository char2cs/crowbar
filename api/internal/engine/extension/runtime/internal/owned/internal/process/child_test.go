package process

import (
	"context"
	"testing"

	witprocess "github.com/char2cs/crowbar/api/internal/engine/extension/runtime/wit/process"

	"github.com/stretchr/testify/require"
)

func dropChild(
	ctx context.Context,
	_ *ledgerFake,
	child witprocess.Child,
) (
	err error,
) {
	return child.Drop(ctx)
}

func releaseChildren(
	ctx context.Context,
	set *ledgerFake,
	_ witprocess.Child,
) (
	err error,
) {
	return set.ReleaseAll(ctx)
}

func TestOwnedChild(t *testing.T) {
	tests := []struct {
		name      string
		act       func(context.Context, *ledgerFake, witprocess.Child) error
		wantKills int
		wantDrops int
	}{
		{name: "drop forgets the child without killing", act: dropChild, wantDrops: 1},
		{name: "release kills then drops", act: releaseChildren, wantKills: 1, wantDrops: 1},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			ctx := context.Background()
			set := newLedger()
			fake := &childFake{}
			result, err := Wrap(processFake{child: fake}, set).Run(ctx, witprocess.Command{})
			require.NoError(t, err)
			require.NoError(t, tt.act(ctx, set, result.Ok))
			require.False(t, set.Held())
			require.Equal(t, tt.wantKills, fake.kills)
			require.Equal(t, tt.wantDrops, fake.drops)
		})
	}
}
