package migration

import "time"

type legacyClient struct {
	ID        string     `gorm:"primaryKey" json:"id"`
	TokenHash string     `gorm:"uniqueIndex" json:"-"`
	Name      string     `json:"name"`
	PairedAt  time.Time  `json:"pairedAt"`
	LastSeen  time.Time  `json:"lastSeen"`
	RevokedAt *time.Time `json:"revokedAt,omitempty"`
}

func (legacyClient) TableName() string {
	return "clients"
}
