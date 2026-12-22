package client_test

import (
	"encoding/json"
	"testing"
	"time"

	"github.com/char2cs/crowbar/api/internal/domain/client"
)

func TestClientJSON(t *testing.T) {
	t.Parallel()

	paired := time.Date(2026, time.January, 2, 3, 4, 5, 0, time.UTC)
	revoked := paired.Add(time.Hour)
	tests := []struct {
		name   string
		client client.Client
		want   string
	}{
		{
			name: "token hash is never serialised",
			client: client.Client{
				ID:        "c1",
				TokenHash: "secret-hash",
				Name:      "laptop",
				PairedAt:  paired,
				LastSeen:  paired,
			},
			want: `{"id":"c1","name":"laptop","pairedAt":"2026-01-02T03:04:05Z","lastSeen":"2026-01-02T03:04:05Z"}`,
		},
		{
			name: "active client omits revokedAt",
			client: client.Client{
				ID:       "c2",
				Name:     "phone",
				PairedAt: paired,
				LastSeen: revoked,
			},
			want: `{"id":"c2","name":"phone","pairedAt":"2026-01-02T03:04:05Z","lastSeen":"2026-01-02T04:04:05Z"}`,
		},
		{
			name: "revoked client exposes revokedAt",
			client: client.Client{
				ID:        "c3",
				TokenHash: "secret-hash",
				Name:      "tablet",
				PairedAt:  paired,
				LastSeen:  paired,
				RevokedAt: &revoked,
			},
			want: `{"id":"c3","name":"tablet","pairedAt":"2026-01-02T03:04:05Z","lastSeen":"2026-01-02T03:04:05Z","revokedAt":"2026-01-02T04:04:05Z"}`,
		},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			requireJSON(t, tc.client, tc.want)
		})
	}
}

func TestClientAdmits(t *testing.T) {
	t.Parallel()

	revoked := time.Date(2026, time.January, 2, 3, 4, 5, 0, time.UTC)
	tests := []struct {
		name   string
		client client.Client
		hash   string
		want   bool
	}{
		{name: "active client with the hash", client: client.Client{TokenHash: "h"}, hash: "h", want: true},
		{name: "another hash", client: client.Client{TokenHash: "h"}, hash: "other"},
		{name: "revoked client with the hash", client: client.Client{TokenHash: "h", RevokedAt: &revoked}, hash: "h"},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			if got := tc.client.Admits(tc.hash); got != tc.want {
				t.Fatalf("Admits(%q) = %v, want %v", tc.hash, got, tc.want)
			}
		})
	}
}

func requireJSON(
	t *testing.T,
	c client.Client,
	want string,
) {
	t.Helper()

	got, err := json.Marshal(c)
	if err != nil {
		t.Fatalf("marshal client: %v", err)
	}
	if string(got) != want {
		t.Fatalf("json = %s, want %s", got, want)
	}
}
