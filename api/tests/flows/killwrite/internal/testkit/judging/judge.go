package judging

import (
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/tests/extkit/manifest"
	"github.com/char2cs/crowbar/api/tests/flows/killwrite/point"
	"github.com/char2cs/crowbar/api/tests/flows/killwrite/world"
)

func Judge(
	t *testing.T,
	name string,
	tests []Judgement,
) {
	t.Helper()
	config := world.Config{
		Subject: manifest.Subject{ID: "x", Version: "1"},
		Update:  manifest.Subject{ID: "x", Version: "2"},
		Migrate: manifest.Subject{ID: "x", Version: "3"},
	}
	var found world.Point
	for _, candidate := range point.All(config) {
		if candidate.Name == name {
			found = candidate
		}
	}
	require.Equal(t, name, found.Name)
	for _, tc := range tests {
		t.Run(tc.Name, func(t *testing.T) {
			require.Equal(t, tc.Applied, found.Applied(tc.Scenario, tc.Snap))
			require.ErrorIs(t, found.Intact(tc.Scenario, tc.Snap), tc.Intact)
		})
	}
}
