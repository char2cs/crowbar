package client_test

import (
	"testing"
	"time"

	"github.com/stretchr/testify/assert"

	"github.com/char2cs/crowbar/api/internal/domain/client"
)

func TestOutdatedNamesOnlyEarlierPairingsOfTheSameDevice(t *testing.T) {
	t.Parallel()

	revoked := time.Date(2026, time.January, 2, 3, 4, 5, 0, time.UTC)
	first := client.Client{ID: "first", Name: "phone"}
	gone := client.Client{ID: "first", Name: "phone", RevokedAt: &revoked}
	lost := client.Client{ID: "lost", Name: "phone", Replaces: "first"}
	second := client.Client{ID: "second", Name: "phone", Replaces: "first"}
	third := client.Client{ID: "third", Name: "phone", Replaces: "second"}
	tablet := client.Client{ID: "tablet", Name: "phone"}
	tests := []struct {
		name   string
		client client.Client
		others []client.Client
		want   []string
	}{
		{name: "a first pairing", client: first, others: []client.Client{tablet, second}},
		{name: "a repeated pairing", client: second, others: []client.Client{first, tablet}, want: []string{"first"}},
		{name: "one that never arrived", client: second, others: []client.Client{first, lost, tablet}, want: []string{"first", "lost"}},
		{name: "one that was never used", client: third, others: []client.Client{first, second, tablet}, want: []string{"first", "second"}},
		{name: "one that is gone already", client: second, others: []client.Client{gone, tablet}},
		{name: "one that is not listed", client: second, others: []client.Client{tablet}},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			assert.Equal(t, tc.want, idsOf(tc.client.Outdated(append(tc.others, tc.client))))
		})
	}
}

func idsOf(clients []client.Client) (ids []string) {
	for _, c := range clients {
		ids = append(ids, c.ID)
	}
	return ids
}
