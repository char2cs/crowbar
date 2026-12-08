package containment_test

import (
	"testing"
	"time"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/domain"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/containment"
)

func exitBlaming(
	ids ...domain.ExtensionID,
) containment.SafemodeExit {
	return containment.SafemodeExit{At: time.Unix(1_000, 0), Blamed: ids}
}

func TestDecide(t *testing.T) {
	tests := []struct {
		name   string
		exits  []containment.SafemodeExit
		expect []domain.ExtensionID
	}{
		{name: "no exits"},
		{
			name:  "two exits are not enough",
			exits: []containment.SafemodeExit{exitBlaming(git), exitBlaming(git)},
		},
		{
			name:   "one id blamed in all three",
			exits:  []containment.SafemodeExit{exitBlaming(git), exitBlaming(git), exitBlaming(git)},
			expect: []domain.ExtensionID{git},
		},
		{
			name:  "different ids each time",
			exits: []containment.SafemodeExit{exitBlaming(git), exitBlaming(other), exitBlaming(git)},
		},
		{
			name:  "an exit that blamed nobody",
			exits: []containment.SafemodeExit{exitBlaming(git), exitBlaming(), exitBlaming(git)},
		},
		{
			name: "several ids in common are sorted",
			exits: []containment.SafemodeExit{
				exitBlaming(other, git),
				exitBlaming(git, other),
				exitBlaming(other, git, "third"),
			},
			expect: []domain.ExtensionID{git, other},
		},
		{
			name: "only the latest three count",
			exits: []containment.SafemodeExit{
				exitBlaming(other),
				exitBlaming(git),
				exitBlaming(git),
				exitBlaming(git),
			},
			expect: []domain.ExtensionID{git},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			require.ElementsMatch(t, tt.expect, containment.Decide(tt.exits))
		})
	}
}
