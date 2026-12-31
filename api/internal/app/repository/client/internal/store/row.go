package store

import (
	"time"

	domainclient "github.com/char2cs/crowbar/api/internal/domain/client"
)

const tableName = "clients"

type row struct {
	ID        string `gorm:"primaryKey"`
	TokenHash string `gorm:"uniqueIndex"`
	Name      string
	PairedAt  time.Time
	LastSeen  time.Time
	RevokedAt *time.Time
	Replaces  string
}

func (row) TableName() string {
	return tableName
}

func fromClient(c domainclient.Client) row {
	return row{
		ID:        c.ID,
		TokenHash: c.TokenHash,
		Name:      c.Name,
		PairedAt:  c.PairedAt,
		LastSeen:  c.LastSeen,
		RevokedAt: c.RevokedAt,
		Replaces:  c.Replaces,
	}
}

func (r row) toClient() domainclient.Client {
	return domainclient.Client{
		ID:        r.ID,
		TokenHash: r.TokenHash,
		Name:      r.Name,
		PairedAt:  r.PairedAt,
		LastSeen:  r.LastSeen,
		RevokedAt: r.RevokedAt,
		Replaces:  r.Replaces,
	}
}
