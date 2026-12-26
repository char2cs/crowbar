package listing_test

import (
	"testing"

	"github.com/char2cs/crowbar/api/internal/domain/agent"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/provider/internal/choice/listing"

	"github.com/stretchr/testify/require"
)

func TestRankingCompare(t *testing.T) {
	ranking := listing.Ranking{
		"first":  {ProviderID: "first", Priority: 1},
		"second": {ProviderID: "second", Priority: 2},
	}
	tests := []struct {
		name string
		a    string
		b    string
		want int
	}{
		{name: "lower priority first", a: "first", b: "second", want: -1},
		{name: "higher priority last", a: "second", b: "first", want: 1},
		{name: "stored before unstored", a: "second", b: "alpha", want: -1},
		{name: "unstored after stored", a: "alpha", b: "first", want: 1},
		{name: "unstored by id", a: "alpha", b: "beta", want: -1},
		{name: "same provider", a: "alpha", b: "alpha", want: 0},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := ranking.Compare(agent.Provider{ID: tt.a}, agent.Provider{ID: tt.b})

			require.Equal(t, tt.want, got)
		})
	}
}
