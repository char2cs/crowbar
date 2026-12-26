package track_test

import (
	"context"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/engine/bus/internal/track"
)

type advance struct {
	source string
	seq    int64
}

type recordingStore struct {
	advanced []advance
}

func (r *recordingStore) Advance(
	_ context.Context,
	_ string,
	source string,
	seq int64,
) error {
	r.advanced = append(r.advanced, advance{source: source, seq: seq})
	return nil
}

func TestCursorPersistsOnlyContiguousSettlement(t *testing.T) {
	tests := []struct {
		name   string
		submit []int64
		settle []int64
		want   []advance
	}{
		{
			name:   "in order",
			submit: []int64{1, 2},
			settle: []int64{1, 2},
			want:   []advance{{"space", 1}, {"space", 2}},
		},
		{
			name:   "out of order waits for the gap",
			submit: []int64{1, 2},
			settle: []int64{2, 1},
			want:   []advance{{"space", 2}},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			store := &recordingStore{}
			delivery := track.New("sub", map[string]int64{}, store)
			drive(delivery, tt.submit, tt.settle)
			require.Equal(t, tt.want, store.advanced)
		})
	}
}

func TestCursorSkipAdvancesWhenIdle(t *testing.T) {
	store := &recordingStore{}
	delivery := track.New("sub", map[string]int64{"space": 3}, store)
	delivery.Skip(context.Background(), "space", 7)
	require.Equal(t, []advance{{"space", 7}}, store.advanced)
}

func drive(
	delivery track.Delivery,
	submit []int64,
	settle []int64,
) {
	for _, seq := range submit {
		delivery.Submit("space", seq)
	}
	for _, seq := range settle {
		delivery.Settle(context.Background(), "space", seq)
	}
}
