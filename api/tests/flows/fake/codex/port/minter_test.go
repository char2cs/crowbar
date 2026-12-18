package port_test

import (
	"testing"

	"github.com/char2cs/crowbar/api/tests/flows/fake/codex/port"

	"github.com/stretchr/testify/require"
)

func TestSequence(t *testing.T) {
	tests := []struct {
		name   string
		prefix string
		want   []string
	}{
		{name: "counts from one", prefix: "id", want: []string{"id-0001", "id-0002", "id-0003"}},
		{name: "keeps the prefix", prefix: "turn", want: []string{"turn-0001", "turn-0002", "turn-0003"}},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			next := port.Sequence(tc.prefix)
			got := []string{next(), next(), next()}
			require.Equal(t, tc.want, got)
		})
	}
}

func TestSequencesAreIndependent(t *testing.T) {
	first, second := port.Sequence("a"), port.Sequence("a")
	require.Equal(t, first(), second())
}
