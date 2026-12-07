package model

import (
	"cmp"
	"slices"
	"time"

	"github.com/char2cs/crowbar/api/internal/domain/client"
)

type ClientView struct {
	ID        string     `json:"id"`
	Name      string     `json:"name"`
	PairedAt  time.Time  `json:"pairedAt"`
	LastSeen  time.Time  `json:"lastSeen"`
	RevokedAt *time.Time `json:"revokedAt,omitempty"`
}

func ClientViewOf(
	source client.Client,
) ClientView {
	return ClientView{
		ID:        source.ID,
		Name:      source.Name,
		PairedAt:  source.PairedAt,
		LastSeen:  source.LastSeen,
		RevokedAt: source.RevokedAt,
	}
}

func ClientViewsOf(
	sources []client.Client,
) (
	views []ClientView,
) {
	views = make([]ClientView, 0, len(sources))
	for _, source := range sources {
		views = append(views, ClientViewOf(source))
	}
	slices.SortFunc(views, compareClientViews)
	return views
}

func compareClientViews(
	a ClientView,
	b ClientView,
) int {
	return cmp.Or(a.PairedAt.Compare(b.PairedAt), cmp.Compare(a.ID, b.ID))
}
