package codex_test

import (
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/tests/flows/fake/codex"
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
			next := codex.Sequence(tc.prefix)
			got := []string{next(), next(), next()}
			require.Equal(t, tc.want, got)
		})
	}
}

func TestSequencesAreIndependent(t *testing.T) {
	first, second := codex.Sequence("a"), codex.Sequence("a")
	require.Equal(t, first(), second())
}
