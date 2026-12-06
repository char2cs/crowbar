package log_test

import (
	"context"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestAppendIsIdempotentOnSourceAndSeq(t *testing.T) {
	ctx := context.Background()
	l := openLog(t)
	first := fact("space", 1, epoch())
	replay := first
	replay.Payload = []byte(`{"changed":true}`)

	require.NoError(t, l.Append(ctx, first))
	require.NoError(t, l.Append(ctx, replay))

	facts, err := l.ReadFrom(ctx, "space", 0, 10)
	require.NoError(t, err)
	require.Len(t, facts, 1)
	require.Equal(t, first.Payload, facts[0].Payload)
	require.True(t, first.Created.Equal(facts[0].Created))
}

func TestReadFrom(t *testing.T) {
	tests := []struct {
		name   string
		source string
		after  int64
		limit  int
		want   []int64
	}{
		{name: "from start", source: "space", after: 0, limit: 10, want: []int64{1, 2, 3}},
		{name: "after cursor", source: "space", after: 1, limit: 10, want: []int64{2, 3}},
		{name: "limited", source: "space", after: 0, limit: 2, want: []int64{1, 2}},
		{name: "caught up", source: "space", after: 3, limit: 10, want: nil},
		{name: "own source only", source: "agent", after: 0, limit: 10, want: []int64{1}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			l := openLog(t)
			appendAll(t, l, "space", []int64{3, 1, 2})
			appendAll(t, l, "agent", []int64{1})

			facts, err := l.ReadFrom(context.Background(), tt.source, tt.after, tt.limit)

			require.NoError(t, err)
			require.Equal(t, tt.want, seqs(facts))
		})
	}
}
