package client

import "time"

type Client struct {
	ID        string     `json:"id"`
	TokenHash string     `json:"-"`
	Name      string     `json:"name"`
	PairedAt  time.Time  `json:"pairedAt"`
	LastSeen  time.Time  `json:"lastSeen"`
	RevokedAt *time.Time `json:"revokedAt,omitempty"`
	Replaces  string     `json:"-"`
}

func (c Client) Admits(
	tokenHash string,
) (
	admitted bool,
) {
	return c.TokenHash == tokenHash && c.RevokedAt == nil
}
