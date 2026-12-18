package owned

import (
	"context"
	"testing"

	"github.com/char2cs/crowbar/api/internal/engine/extension/runtime/wit"

	"github.com/stretchr/testify/require"
)

func dropChild(
	ctx context.Context,
	_ *handleSet,
	child wit.ProcessChild,
) (
	err error,
) {
	return child.Drop(ctx)
}

func releaseChildren(
	ctx context.Context,
	set *handleSet,
	_ wit.ProcessChild,
) (
	err error,
) {
	return set.ReleaseAll(ctx)
}

func TestOwnedChild(t *testing.T) {
	tests := []struct {
		name      string
		act       func(context.Context, *handleSet, wit.ProcessChild) error
		wantKills int
		wantDrops int
	}{
		{name: "drop forgets the child without killing", act: dropChild, wantDrops: 1},
		{name: "release kills then drops", act: releaseChildren, wantKills: 1, wantDrops: 1},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			ctx := context.Background()
			set := New()
			fake := &childFake{}
			result, err := set.Wrap(wit.Imports{Process: processFake{child: fake}}).Process.Run(ctx, wit.ProcessCommand{})
			require.NoError(t, err)
			require.NoError(t, tt.act(ctx, set, result.Ok))
			require.Empty(t, set.live)
			require.Equal(t, tt.wantKills, fake.kills)
			require.Equal(t, tt.wantDrops, fake.drops)
		})
	}
}
