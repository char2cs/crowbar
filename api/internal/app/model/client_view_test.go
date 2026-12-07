package model_test

import (
	"testing"
	"time"

	"github.com/stretchr/testify/assert"

	"github.com/char2cs/crowbar/api/internal/app/model"
	"github.com/char2cs/crowbar/api/internal/domain/client"
)

func TestClientViewOf(t *testing.T) {
	paired := time.Date(2026, 1, 2, 3, 4, 5, 0, time.UTC)
	revoked := paired.Add(time.Hour)
	tests := []struct {
		name   string
		source client.Client
		want   model.ClientView
	}{
		{
			"token hash is not exposed",
			client.Client{ID: "c1", TokenHash: "secret", Name: "phone", PairedAt: paired, LastSeen: paired},
			model.ClientView{ID: "c1", Name: "phone", PairedAt: paired, LastSeen: paired},
		},
		{
			"revoked client",
			client.Client{ID: "c2", RevokedAt: &revoked},
			model.ClientView{ID: "c2", RevokedAt: &revoked},
		},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			assert.Equal(t, tc.want, model.ClientViewOf(tc.source))
		})
	}
}

func TestClientViewsOf(t *testing.T) {
	early := time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)
	late := early.Add(time.Hour)
	tests := []struct {
		name    string
		sources []client.Client
		wantIDs []string
	}{
		{"empty", nil, []string{}},
		{
			"sorted by pairing time then id",
			[]client.Client{{ID: "c", PairedAt: late}, {ID: "b", PairedAt: early}, {ID: "a", PairedAt: early}},
			[]string{"a", "b", "c"},
		},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			assert.Equal(t, tc.wantIDs, clientViewIDs(model.ClientViewsOf(tc.sources)))
		})
	}
}

func clientViewIDs(
	views []model.ClientView,
) (
	ids []string,
) {
	ids = make([]string, 0, len(views))
	for _, view := range views {
		ids = append(ids, view.ID)
	}
	return ids
}
