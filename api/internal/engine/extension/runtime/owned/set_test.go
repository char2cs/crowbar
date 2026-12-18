package owned

import (
	"context"
	"errors"
	"testing"

	"github.com/char2cs/crowbar/api/internal/engine/extension/runtime/wit"

	"github.com/stretchr/testify/require"
)

var errReleaseFailed = errors.New("release failed")

type releasableFake struct {
	released int
	err      error
}

func (fake *releasableFake) release(context.Context) (err error) {
	fake.released++
	return fake.err
}

func trackedSet(
	fakes []*releasableFake,
	forgotten int,
) (
	set *set,
) {
	set = newSet()
	for _, fake := range fakes {
		set.track(fake)
	}
	for _, fake := range fakes[:forgotten] {
		set.forget(fake)
	}
	return set
}

func releasedCounts(fakes []*releasableFake) (counts []int) {
	for _, fake := range fakes {
		counts = append(counts, fake.released)
	}
	return counts
}

func TestHandleSetReleaseAll(t *testing.T) {
	tests := []struct {
		name       string
		fakes      []*releasableFake
		forgotten  int
		wantErr    error
		wantCounts []int
	}{
		{name: "nothing tracked"},
		{name: "every tracked handle", fakes: []*releasableFake{{}, {}}, wantCounts: []int{1, 1}},
		{name: "forgotten handle is skipped", fakes: []*releasableFake{{}, {}}, forgotten: 1, wantCounts: []int{0, 1}},
		{name: "errors are joined", fakes: []*releasableFake{{err: errReleaseFailed}, {}}, wantErr: errReleaseFailed, wantCounts: []int{1, 1}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			set := trackedSet(tt.fakes, tt.forgotten)
			require.ErrorIs(t, set.ReleaseAll(context.Background()), tt.wantErr)
			require.Empty(t, set.live)
			require.Equal(t, tt.wantCounts, releasedCounts(tt.fakes))
			require.NoError(t, set.ReleaseAll(context.Background()))
		})
	}
}

func TestHandleSetWrapKeepsMissingImportsNil(t *testing.T) {
	wrapped := newSet().Wrap(wit.Imports{})
	require.Nil(t, wrapped.Process)
	require.Nil(t, wrapped.Operations)
}

func TestHandleSetHeld(t *testing.T) {
	tests := []struct {
		name      string
		fakes     []*releasableFake
		forgotten int
		want      bool
	}{
		{name: "nothing tracked"},
		{name: "tracked handle", fakes: []*releasableFake{{}}, want: true},
		{name: "every handle forgotten", fakes: []*releasableFake{{}, {}}, forgotten: 2},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			require.Equal(t, tt.want, trackedSet(tt.fakes, tt.forgotten).Held())
		})
	}
}

func TestNewHoldsNothing(t *testing.T) {
	owner := New()
	require.False(t, owner.Held())
	require.NoError(t, owner.ReleaseAll(context.Background()))
}
