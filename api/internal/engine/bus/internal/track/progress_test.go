package track

import (
	"testing"

	"github.com/stretchr/testify/require"
)

type step struct {
	settle int64
	cursor int64
	moved  bool
}

func TestProgressSettle(t *testing.T) {
	tests := []struct {
		name      string
		submitted []int64
		steps     []step
	}{
		{
			name:      "contiguous",
			submitted: []int64{4, 5, 6},
			steps:     []step{{4, 4, true}, {5, 5, true}, {6, 6, true}},
		},
		{
			name:      "out of order moves over the whole run",
			submitted: []int64{1, 2, 3},
			steps:     []step{{3, 0, false}, {2, 0, false}, {1, 3, true}},
		},
		{
			name:      "duplicate submit queues once",
			submitted: []int64{1, 1, 2},
			steps:     []step{{1, 1, true}, {2, 2, true}},
		},
		{
			name:      "unknown seq is ignored",
			submitted: []int64{5},
			steps:     []step{{9, 0, false}, {5, 5, true}},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			p := newProgress(map[string]int64{})
			submitAll(p, tt.submitted)
			requireSteps(t, p, tt.steps)
			require.Empty(t, p.settled["space"])
		})
	}
}

func TestProgressSkip(t *testing.T) {
	tests := []struct {
		name    string
		pending []int64
		next    int64
		cursor  int64
		moved   bool
	}{
		{name: "idle advances", next: 7, cursor: 7, moved: true},
		{name: "pending blocks", pending: []int64{6}, next: 7},
		{name: "at cursor stays", next: 3},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			p := newProgress(map[string]int64{"space": 3})
			submitAll(p, tt.pending)
			cursor, moved := p.skip("space", tt.next)
			require.Equal(t, tt.moved, moved)
			require.Equal(t, tt.cursor, cursor)
		})
	}
}

func submitAll(
	p *progress,
	seqs []int64,
) {
	for _, seq := range seqs {
		p.submit("space", seq)
	}
}

func requireSteps(
	t *testing.T,
	p *progress,
	steps []step,
) {
	t.Helper()
	for _, s := range steps {
		cursor, moved := p.settle("space", s.settle)
		require.Equal(t, s.moved, moved)
		require.Equal(t, s.cursor, cursor)
	}
}
